package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(8)
		table.String("name").Length(100)
		table.Timestamps()
		table.Unique("user_id", "kind", "name")
	})
	if err != nil {
		return err
	}

	// Users who registered before categories existed get the default set. This list is a frozen copy of
	// actions.CreateDefaultCategories as it was when this migration was written.
	_, err = db.Exec(ctx, `
		insert into categories (user_id, kind, name, created_at, updated_at)
		select u.id, d.kind, d.name, now(), now()
		from users u
		cross join (values
			('expense', 'ค่าสินค้าและวัตถุดิบ'),
			('expense', 'ค่าจ้างและเงินเดือน'),
			('expense', 'ค่าเช่า'),
			('expense', 'ค่าน้ำ ค่าไฟ โทรศัพท์และอินเทอร์เน็ต'),
			('expense', 'ค่าเดินทางและขนส่ง'),
			('expense', 'ค่าโฆษณาและการตลาด'),
			('expense', 'ค่าอุปกรณ์และเครื่องใช้สำนักงาน'),
			('expense', 'ค่าบริการวิชาชีพ'),
			('expense', 'ค่าธรรมเนียมธนาคาร'),
			('expense', 'ค่าใช้จ่ายอื่น'),
			('income', 'ดอกเบี้ยรับ'),
			('income', 'รายได้อื่น')
		) as d(kind, name)`)

	return err
}
