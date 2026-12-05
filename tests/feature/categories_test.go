package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func categoryNamed(kind models.EntryKind, name string) func(*models.Category) {
	return func(c *models.Category) {
		c.Kind = kind
		c.Name = name
	}
}

func TestGuestsCannotReachCategories(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/categories").AssertRedirect("/login")
	client.WithoutRedirects().Post("/categories", url.Values{"kind": {"expense"}, "name": {"x"}}).AssertRedirect("/login")
	client.AssertDatabaseEmpty("categories")
}

func TestRegisteringCreatesTheDefaultCategoriesForTheNewUserOnly(t *testing.T) {
	client := tests.New(t)
	other := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {"Somchai"},
		"email":                 {"somchai@example.test"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirectToRoute("dashboard")

	created, err := model.Query[models.User]().WhereEq("email", "somchai@example.test").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("categories", 12)
	for _, name := range []string{"ค่าสินค้าและวัตถุดิบ", "ค่าเช่า", "ค่าน้ำ ค่าไฟ โทรศัพท์และอินเทอร์เน็ต", "ค่าใช้จ่ายอื่น"} {
		client.AssertDatabaseHas("categories", db.Values{"user_id": created.ID, "kind": "expense", "name": name})
	}
	for _, name := range []string{"ดอกเบี้ยรับ", "รายได้อื่น"} {
		client.AssertDatabaseHas("categories", db.Values{"user_id": created.ID, "kind": "income", "name": name})
	}
	client.AssertDatabaseMissing("categories", db.Values{"user_id": other.ID})
}

func TestTheIndexListsOnlyOwnCategoriesByKind(t *testing.T) {
	client := tests.New(t)
	userA := client.Create(factories.User)
	userB := client.Create(factories.User)
	client.Create(factories.Category.For("user", userA), categoryNamed(models.KindExpense, "Beta"))
	client.Create(factories.Category.For("user", userA), categoryNamed(models.KindExpense, "Alpha"))
	client.Create(factories.Category.For("user", userA), categoryNamed(models.KindIncome, "Gamma"))
	client.Create(factories.Category.For("user", userB), categoryNamed(models.KindExpense, "Aaa rival"))
	client.Create(factories.Category.For("user", userB), categoryNamed(models.KindIncome, "Aaa rival income"))

	client.ActingAs(&userA).Get("/categories").
		AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("expense.0.name", "Alpha").
		AssertProp("expense.1.name", "Beta").
		AssertProp("income.0.name", "Gamma").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("expense", 2).Count("income", 1)
		})
}

func TestStoringACategoryCreatesItForTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/categories").
		Post("/categories", url.Values{"kind": {"income"}, "name": {"  ค่าคอมมิชชัน  "}}).
		AssertRedirect("/categories").
		AssertSessionHas("status", "เพิ่มหมวดหมู่แล้ว")

	client.AssertDatabaseCount("categories", 1)
	client.AssertDatabaseHas("categories", db.Values{"user_id": user.ID, "kind": "income", "name": "ค่าคอมมิชชัน"})
}

func TestACategoryNeedsAKindAndAName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acting := client.ActingAs(&user).From("/categories")

	acting.Post("/categories", url.Values{"kind": {"expense"}, "name": {""}}).AssertRedirectBackWithErrors("name")
	acting.Post("/categories", url.Values{"kind": {"other"}, "name": {"x"}}).AssertRedirectBackWithErrors("kind")

	client.AssertDatabaseEmpty("categories")
}

func TestRenamingACategorySavesTheNewNameAndKeepsTheKind(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user), categoryNamed(models.KindIncome, "Old"))

	client.ActingAs(&user).From("/categories").
		Put(fmt.Sprintf("/categories/%d", category.ID), url.Values{"kind": {"expense"}, "name": {"New"}}).
		AssertRedirect("/categories").
		AssertSessionHas("status", "บันทึกหมวดหมู่แล้ว")

	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "kind": "income", "name": "New"})
}

func TestDeletingACategoryRemovesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))

	client.ActingAs(&user).Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirect("/categories").
		AssertSessionHas("status", "ลบหมวดหมู่แล้ว")

	client.AssertModelMissing(&category)
}

func TestADuplicateNameInTheSameKindIsInvalidButAllowedInTheOtherKind(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	existing := client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "Rent"))
	other := client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "Fees"))
	acting := client.ActingAs(&user).From("/categories")

	acting.Post("/categories", url.Values{"kind": {"expense"}, "name": {"Rent"}}).AssertRedirectBackWithErrors("name")
	acting.Put(fmt.Sprintf("/categories/%d", other.ID), url.Values{"name": {"Rent"}}).AssertRedirectBackWithErrors("name")
	client.AssertDatabaseCount("categories", 2)

	acting.Post("/categories", url.Values{"kind": {"income"}, "name": {"Rent"}}).AssertRedirect("/categories")
	client.AssertDatabaseCount("categories", 3)
	client.AssertDatabaseHas("categories", db.Values{"id": existing.ID, "name": "Rent"})
	client.AssertDatabaseHas("categories", db.Values{"id": other.ID, "name": "Fees"})
}

func TestAnotherUsersCategoryIsNotFoundAndUnchanged(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", owner), categoryNamed(models.KindExpense, "Owner's"))
	path := fmt.Sprintf("/categories/%d", category.ID)
	acting := client.ActingAs(&intruder).From("/categories")

	acting.Put(path, url.Values{"name": {"Hijacked"}}).AssertNotFound()
	acting.Delete(path).AssertNotFound()

	client.AssertDatabaseCount("categories", 1)
	client.AssertDatabaseHas("categories", db.Values{"id": category.ID, "user_id": owner.ID, "name": "Owner's"})
}
