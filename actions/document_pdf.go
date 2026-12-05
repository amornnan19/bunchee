package actions

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/process"

	"app/models"
	"app/services"
)

// ErrPDFNotConfigured means CHROME_BIN is empty, so there is no browser to print with.
var ErrPDFNotConfigured = errors.New("documents: CHROME_BIN is not set")

// Shorter than the router's 30 s deadline, or it never fires and the request ends as a 503 instead.
const pdfTimeout = 20 * time.Second

// RenderDocumentPDF prints a document, with its items loaded, to a PDF in a fresh temporary directory and returns
// the PDF's path. The caller removes the directory (filepath.Dir of the path) once it is done with the file; when
// this returns an error the directory is already gone.
func RenderDocumentPDF(ctx context.Context, doc models.Document) (path string, err error) {
	chrome := services.From(ctx).PDF.ChromeBin
	if chrome == "" {
		return "", ErrPDFNotConfigured
	}

	html, err := RenderDocumentHTML(ctx, doc)
	if err != nil {
		return "", fmt.Errorf("documents: rendering the html of %s: %w", doc.Number, err)
	}

	dir, err := os.MkdirTemp("", "bunchee-pdf-*")
	if err != nil {
		return "", fmt.Errorf("documents: creating the pdf directory: %w", err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()

	input := filepath.Join(dir, "document.html")
	output := filepath.Join(dir, "document.pdf")
	if err := os.WriteFile(input, html, 0o600); err != nil {
		return "", fmt.Errorf("documents: writing the html of %s: %w", doc.Number, err)
	}

	source := url.URL{Scheme: "file", Path: input}
	_, err = process.Timeout(pdfTimeout).EnsureSuccessful().Run(ctx, chrome,
		"--headless=new", "--disable-gpu", "--no-pdf-header-footer",
		"--print-to-pdf="+output, source.String())
	if err != nil {
		return "", fmt.Errorf("documents: printing %s to pdf: %w", doc.Number, err)
	}

	info, err := os.Stat(output)
	switch {
	case err != nil:
		return "", fmt.Errorf("documents: printing %s produced no pdf: %w", doc.Number, err)
	case info.Size() == 0:
		return "", fmt.Errorf("documents: printing %s produced an empty pdf", doc.Number)
	}

	return output, nil
}
