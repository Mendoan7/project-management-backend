package types

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type UUIDArray []uuid.UUID

// Scan implements the sql.Scanner interface for UUIDArray
func (a *UUIDArray) Scan(value interface{}) error {
	//
	var str string

	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	default:
		return errors.New("failed to parse UUIDArray: unsupported type")
	}

	str = strings.TrimPrefix(str,"{")
	str = strings.TrimSuffix(str,"}")
	parts := strings.Split(str, ",")

	// make([]type, length, capacity)
	*a = make(UUIDArray, 0, len(parts))
	// cara penggunaan for adalah for index, value := range collection
	for _ , part := range parts {
		part = strings.TrimSpace(strings.Trim(part,`"`)) // akan menghapus spasi dan tanda petik
		if part == "" {
			continue
		} // mengabaikan string kosong
		u, err := uuid.Parse(part) // parsing string ke UUID
		if err != nil {
			return fmt.Errorf("invalid uuid in array : %v", err) // mengembalikan error jika parsing gagal
		}
		*a = append(*a, u) // menambahkan UUID ke array
	}
	return nil
} 

// Tidak menggunakan pointer receiver karena kita tidak perlu mengubah nilai asli
// Value mengimplementasikan driver.Valuer interface untuk UUIDArray
func (a UUIDArray) Value()(driver.Value, error) { 
	if len(a) == 0 {
		return "{}", nil // mengembalikan array kosong dalam format Postgres
	}
	postgreFormat := make ([]string,0,len(a))
	for _, value := range a{
		postgreFormat = append(postgreFormat,fmt.Sprintf(`"%s"`, value.String())) // menambahkan tanda petik pada setiap UUID
	}
	return "{" + strings.Join(postgreFormat,",") + "}", nil // mengembalikan string dalam format Postgres
}

// Memberitahu GORM bahwa tipe data ini adalah array UUID
func (UUIDArray) GormDataType() string {
	return "uuid[]"
} 