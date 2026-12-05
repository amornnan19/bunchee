package feature_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func samplePDF(t *testing.T, field string) webtest.File {
	t.Helper()
	content, err := os.ReadFile("testdata/sample.pdf")
	if err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: "bill.pdf", Content: content}
}

// onlyEntry reads the single ledger entry of the test.
func onlyEntry(t *testing.T, client *laraveltest.Client) models.LedgerEntry {
	t.Helper()
	entry, err := model.Query[models.LedgerEntry]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return entry
}

// storedFiles lists every file under a directory of the faked disk.
func storedFiles(t *testing.T, client *laraveltest.Client, directory string) []string {
	t.Helper()
	var files []string
	for path, err := range storage.AllFiles(client.Context(), directory) {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}

	return files
}

// entryWithFile is an entry of the user whose attachment is really on the faked disk.
func entryWithFile(t *testing.T, client *laraveltest.Client, user models.User, name string, content []byte) models.LedgerEntry {
	t.Helper()
	category := client.Create(factories.Category.For("user", user))
	path := fmt.Sprintf("entries/%d/%s", user.ID, name)
	if err := storage.Put(client.Context(), path, content); err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.LedgerEntry.For("user", user).For("category", category), func(e *models.LedgerEntry) {
		original := "bill.pdf"
		e.AttachmentPath, e.AttachmentName = &path, &original
	})
}

func TestStoringAnImageWritesOneFileUnderTheUsersDirectory(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))

	client.ActingAs(&user).From("/entries/create").
		Upload("/entries", entryForm(category, nil), webtest.FakeImage("attachment", "../../receipt.png", 40, 30)).
		AssertRedirect("/entries")

	entry := onlyEntry(t, client)
	files := storedFiles(t, client, "entries")
	if len(files) != 1 || entry.AttachmentPath == nil || files[0] != *entry.AttachmentPath {
		t.Fatalf("files %v, row path %v: want exactly the file the row points at", files, entry.AttachmentPath)
	}
	if prefix := fmt.Sprintf("entries/%d/", user.ID); !strings.HasPrefix(*entry.AttachmentPath, prefix) || !strings.HasSuffix(*entry.AttachmentPath, ".png") {
		t.Fatalf("path %q is not %s<random>.png", *entry.AttachmentPath, prefix)
	}
	if strings.Contains(*entry.AttachmentPath, "receipt") {
		t.Fatalf("path %q carries the client's file name", *entry.AttachmentPath)
	}
	if entry.AttachmentName == nil || *entry.AttachmentName != "receipt.png" {
		t.Fatalf("attachment_name %v, want the base name receipt.png", entry.AttachmentName)
	}
	client.Disk("local").AssertExists(*entry.AttachmentPath)
}

func TestARealPDFIsAccepted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))

	client.ActingAs(&user).From("/entries/create").
		Upload("/entries", entryForm(category, nil), samplePDF(t, "attachment")).
		AssertRedirect("/entries")

	entry := onlyEntry(t, client)
	if entry.AttachmentPath == nil || !strings.HasSuffix(*entry.AttachmentPath, ".pdf") {
		t.Fatalf("path %v, want a .pdf", entry.AttachmentPath)
	}
	client.Disk("local").AssertExists(*entry.AttachmentPath)
}

func TestAnUnreadableOrOversizedAttachmentIsInvalidAndStoresNothing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Upload("/entries", entryForm(category, nil), webtest.FakeFile("attachment", "x.pdf", 10)).
		AssertRedirectBackWithErrors("attachment")
	acting.Upload("/entries", entryForm(category, nil), webtest.File{Field: "attachment", Name: "x.png", Content: []byte("<?php echo 1;")}).
		AssertRedirectBackWithErrors("attachment")

	big := append([]byte("%PDF-1.4\n"), make([]byte, 10*1024*1024)...)
	acting.Upload("/entries", entryForm(category, nil), webtest.File{Field: "attachment", Name: "big.pdf", Content: big}).
		AssertRedirectBackWithErrors("attachment")

	client.AssertDatabaseEmpty("ledger_entries")
	if files := storedFiles(t, client, "entries"); len(files) != 0 {
		t.Fatalf("files %v stored for invalid uploads", files)
	}
}

func TestAnInvalidFormStoresNoFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))

	// A good file with a future date: the form rules pass, problem() refuses.
	client.ActingAs(&user).From("/entries/create").
		Upload("/entries", entryForm(category, map[string]string{"entry_date": "2999-01-01"}), webtest.FakeImage("attachment", "a.png", 5, 5)).
		AssertRedirectBackWithErrors("entry_date")

	client.AssertDatabaseEmpty("ledger_entries")
	if files := storedFiles(t, client, "entries"); len(files) != 0 {
		t.Fatalf("files %v stored for a refused form", files)
	}
}

func TestUpdatingWithANewFileReplacesTheOldOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "old.pdf", []byte("old"))
	oldPath := *entry.AttachmentPath
	category, err := model.Query[models.Category]().WhereEq("id", entry.CategoryID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := entryForm(category, map[string]string{"description": "Updated"})
	form.Set("_method", "PUT")
	client.ActingAs(&user).From("/entries").
		Upload(fmt.Sprintf("/entries/%d", entry.ID), form, webtest.FakeImage("attachment", "new.png", 8, 8)).
		AssertRedirect("/entries")

	updated := onlyEntry(t, client)
	if updated.Description != "Updated" {
		t.Fatalf("description %q: the multipart PUT did not update the row", updated.Description)
	}
	if updated.AttachmentPath == nil || *updated.AttachmentPath == oldPath || *updated.AttachmentName != "new.png" {
		t.Fatalf("row %v / %v still points at the old file", updated.AttachmentPath, updated.AttachmentName)
	}
	client.Disk("local").AssertMissing(oldPath).AssertExists(*updated.AttachmentPath)
	if files := storedFiles(t, client, "entries"); len(files) != 1 {
		t.Fatalf("files %v, want only the new one", files)
	}
}

func TestUpdatingWithoutAFileKeepsTheStoredOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "keep.pdf", []byte("keep"))
	category, err := model.Query[models.Category]().WhereEq("id", entry.CategoryID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).From("/entries").
		Put(fmt.Sprintf("/entries/%d", entry.ID), entryForm(category, map[string]string{"description": "Edited"})).
		AssertRedirect("/entries")

	client.AssertDatabaseHas("ledger_entries", db.Values{"id": entry.ID, "description": "Edited", "attachment_path": *entry.AttachmentPath})
	client.Disk("local").AssertExists(*entry.AttachmentPath)
}

func TestRemoveAttachmentClearsTheColumnsAndTheFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "gone.pdf", []byte("bye"))
	category, err := model.Query[models.Category]().WhereEq("id", entry.CategoryID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).From("/entries").
		Put(fmt.Sprintf("/entries/%d", entry.ID), entryForm(category, map[string]string{"remove_attachment": "1"})).
		AssertRedirect("/entries")

	updated := onlyEntry(t, client)
	if updated.AttachmentPath != nil || updated.AttachmentName != nil {
		t.Fatalf("columns %v / %v not cleared", updated.AttachmentPath, updated.AttachmentName)
	}
	client.Disk("local").AssertMissing(*entry.AttachmentPath)
}

func TestARefusedUpdateKeepsTheOldFileAndStoresNoNewOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "safe.pdf", []byte("safe"))
	category, err := model.Query[models.Category]().WhereEq("id", entry.CategoryID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := entryForm(category, map[string]string{"entry_date": "2999-01-01", "remove_attachment": "1"})
	form.Set("_method", "PUT")
	client.ActingAs(&user).From("/entries").
		Upload(fmt.Sprintf("/entries/%d", entry.ID), form, webtest.FakeImage("attachment", "new.png", 8, 8)).
		AssertRedirectBackWithErrors("entry_date")

	client.Disk("local").AssertExists(*entry.AttachmentPath)
	if files := storedFiles(t, client, "entries"); len(files) != 1 {
		t.Fatalf("files %v, want only the old one", files)
	}
}

func TestDestroyingAnEntryRemovesItsFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "doomed.pdf", []byte("x"))

	client.ActingAs(&user).From("/entries").Delete(fmt.Sprintf("/entries/%d", entry.ID)).AssertRedirect("/entries")

	client.AssertDatabaseEmpty("ledger_entries")
	client.Disk("local").AssertMissing(*entry.AttachmentPath)
}

func TestTheOwnerGetsTheFileInlineWithItsType(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	content := samplePDF(t, "attachment").Content
	entry := entryWithFile(t, client, user, "mine.pdf", content)

	res := client.ActingAs(&user).Get(fmt.Sprintf("/entries/%d/attachment", entry.ID)).AssertOK()
	res.AssertHeader("Content-Type", "application/pdf")
	res.AssertHeader("Cache-Control", "private, no-store")
	if got := res.Header.Get("Content-Disposition"); !strings.HasPrefix(got, "inline") {
		t.Fatalf("Content-Disposition %q, want inline", got)
	}
	if res.Body != string(content) {
		t.Fatalf("body is not the stored file")
	}
}

func TestAnotherUserAnEntryWithoutAFileAndGuestsCannotOpenTheAttachment(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "private.pdf", []byte("secret"))
	category := client.Create(factories.Category.For("user", user))
	bare := client.Create(factories.LedgerEntry.For("user", user).For("category", category))

	client.ActingAs(&other).Get(fmt.Sprintf("/entries/%d/attachment", entry.ID)).AssertNotFound()
	client.ActingAs(&user).Get(fmt.Sprintf("/entries/%d/attachment", bare.ID)).AssertNotFound()
	client.WithoutRedirects().Get(fmt.Sprintf("/entries/%d/attachment", entry.ID)).AssertRedirect("/login")
}

func TestTheAttachmentPathNeverReachesTheClient(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "hidden.pdf", []byte("x"))

	res := client.ActingAs(&user).Get(fmt.Sprintf("/entries/%d/edit", entry.ID)).
		AssertProp("entry.has_attachment", true).
		AssertProp("entry.attachment_name", "bill.pdf")
	if strings.Contains(res.Body, "hidden.pdf") {
		t.Fatalf("the stored path is in the page")
	}
}

func TestAnInvalidUTF8FileNameIsStoredAsAValidOne(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	image := webtest.FakeImage("attachment", "bad\xffname.png", 8, 8)

	client.ActingAs(&user).From("/entries/create").
		Upload("/entries", entryForm(category, nil), image).
		AssertRedirect("/entries")

	entry := onlyEntry(t, client)
	if entry.AttachmentName == nil || !utf8.ValidString(*entry.AttachmentName) || *entry.AttachmentName != "badname.png" {
		t.Fatalf("attachment_name %v, want the valid name badname.png", entry.AttachmentName)
	}
}

func TestANewFileWinsOverRemoveAttachmentOnUpdate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	entry := entryWithFile(t, client, user, "old.pdf", []byte("old"))
	oldPath := *entry.AttachmentPath
	category, err := model.Query[models.Category]().WhereEq("id", entry.CategoryID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := entryForm(category, map[string]string{"remove_attachment": "1"})
	form.Set("_method", "PUT")
	client.ActingAs(&user).From("/entries").
		Upload(fmt.Sprintf("/entries/%d", entry.ID), form, webtest.FakeImage("attachment", "new.png", 8, 8)).
		AssertRedirect("/entries")

	updated := onlyEntry(t, client)
	if updated.AttachmentPath == nil || *updated.AttachmentPath == oldPath || *updated.AttachmentName != "new.png" {
		t.Fatalf("row %v / %v: the new file did not win", updated.AttachmentPath, updated.AttachmentName)
	}
	client.Disk("local").AssertMissing(oldPath).AssertExists(*updated.AttachmentPath)
	if files := storedFiles(t, client, "entries"); len(files) != 1 {
		t.Fatalf("files %v, want only the new one", files)
	}
}
