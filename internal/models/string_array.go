package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

type StringList []string

func (p StringList) Value() (driver.Value, error) {
	return json.Marshal(p)
}

func (p *StringList) Scan(data interface{}) error {
	switch v := data.(type) {
	case nil:
		*p = nil
		return nil
	case []byte:
		if len(v) == 0 {
			*p = nil
			return nil
		}
		return json.Unmarshal(v, p)
	case string:
		if v == "" {
			*p = nil
			return nil
		}
		return json.Unmarshal([]byte(v), p)
	default:
		return errors.New("StringList scan unsupported type")
	}
}
