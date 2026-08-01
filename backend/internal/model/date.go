package model

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// Date 表示「仅日期」字段（对应 MySQL DATE 列）。
// 反序列化兼容前端传入的 "2006-01-02"、RFC3339 以及空串；
// 零值表示未设置，JSON 序列化为 null，入库为 NULL。
type Date struct {
	time.Time
}

// UnmarshalJSON 接受 "YYYY-MM-DD" / RFC3339 / 空串 / null。
func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	if s == "" || s == "null" {
		d.Time = time.Time{}
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		d.Time = t
		return nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return fmt.Errorf("日期格式应为 YYYY-MM-DD，收到 %q", s)
	}
	d.Time = t
	return nil
}

// MarshalJSON 输出 "YYYY-MM-DD"，零值输出 null。
func (d Date) MarshalJSON() ([]byte, error) {
	if d.Time.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Time.Format("2006-01-02") + `"`), nil
}

// Value 实现 driver.Valuer：零值写入 NULL。
func (d Date) Value() (driver.Value, error) {
	if d.Time.IsZero() {
		return nil, nil
	}
	return d.Time.Format("2006-01-02"), nil
}

// Scan 实现 sql.Scanner：兼容 nil / time.Time / []byte / string。
func (d *Date) Scan(v interface{}) error {
	switch t := v.(type) {
	case nil:
		d.Time = time.Time{}
		return nil
	case time.Time:
		d.Time = t
		return nil
	case []byte:
		return d.parse(string(t))
	case string:
		return d.parse(t)
	default:
		return fmt.Errorf("cannot scan %T into model.Date", v)
	}
}

func (d *Date) parse(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		d.Time = time.Time{}
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		d.Time = t
		return nil
	}
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}
