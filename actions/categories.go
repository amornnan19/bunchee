package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

var defaultCategories = []models.Category{
	{Kind: models.KindExpense, Name: "ค่าสินค้าและวัตถุดิบ"},
	{Kind: models.KindExpense, Name: "ค่าจ้างและเงินเดือน"},
	{Kind: models.KindExpense, Name: "ค่าเช่า"},
	{Kind: models.KindExpense, Name: "ค่าน้ำ ค่าไฟ โทรศัพท์และอินเทอร์เน็ต"},
	{Kind: models.KindExpense, Name: "ค่าเดินทางและขนส่ง"},
	{Kind: models.KindExpense, Name: "ค่าโฆษณาและการตลาด"},
	{Kind: models.KindExpense, Name: "ค่าอุปกรณ์และเครื่องใช้สำนักงาน"},
	{Kind: models.KindExpense, Name: "ค่าบริการวิชาชีพ"},
	{Kind: models.KindExpense, Name: "ค่าธรรมเนียมธนาคาร"},
	{Kind: models.KindExpense, Name: "ค่าใช้จ่ายอื่น"},
	{Kind: models.KindIncome, Name: "ดอกเบี้ยรับ"},
	{Kind: models.KindIncome, Name: "รายได้อื่น"},
}

// CreateDefaultCategories gives a new user the starting set of expense and income categories in one insert.
func CreateDefaultCategories(ctx context.Context, userID int64) error {
	categories := make([]models.Category, len(defaultCategories))
	for i, category := range defaultCategories {
		category.UserID = userID
		categories[i] = category
	}

	return model.InsertMany(ctx, categories)
}
