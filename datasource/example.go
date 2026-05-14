package datasource

import (
	"context"
	"fmt"
	"time"
)

func init() {
	Register("example", &ExampleSource{})
}

// ExampleSource is a sample implementation of DataSource.
// ใช้เป็น template สำหรับเขียน data source จริง (HOSxP, API, Sheets, etc.)
type ExampleSource struct{}

func (s *ExampleSource) Name() string {
	return "Example Source (template)"

}

func (s *ExampleSource) Fetch(ctx context.Context) ([]PostData, error) {
	now := time.Now().Format("2006-01-02 15:04")

	return []PostData{
		{
			Title: fmt.Sprintf("รายงานอัตโนมัติ — %s", now),
			Content: `<p>นี่คือโพสต์ตัวอย่างจาก Data Source Framework</p>
<ul>
  <li>สถานะ: ทดสอบระบบ</li>
  <li>เวลา: ` + now + `</li>
</ul>
<p>หมายเหตุ: <strong>แทนที่ content นี้ด้วยข้อมูลจากระบบจริง</strong></p>
<p>วิธีเพิ่ม Data Source จริง:</p>
<ol>
  <li>สร้างไฟล์ใหม่ใน <code>datasource/</code> เช่น <code>hosxp.go</code></li>
  <li>struct ที่ implement <code>DataSource</code> interface (Name + Fetch)</li>
  <li>เรียก <code>Register("ชื่อ", &YourSource{})</code> ใน <code>init()</code></li>
  <li>รันด้วย <code>-source ชื่อ</code></li>
</ol>`,
			Labels: []string{"ทดสอบ", "Go", "Blogger API"},
		},
	}, nil
}
