package marshal

import (
	"encoding/json"
	"encoding/xml"
	"io"
)

type UserCombined struct {
	XMLName  xml.Name `xml:"user"`
	Id       int      `json:"id" xml:"id"`
	Username string   `json:"name" xml:"name"`
	Email    string   `json:"email" xml:"email"`
}

func ConvertJSONToXML(r io.Reader) string {
	decoder := json.NewDecoder(r)
	var u UserCombined
	if err := decoder.Decode(&u); err != nil {
		return ""
	}

	data, err := xml.MarshalIndent(u, "", "  ")
	if err != nil {
		return ""
	}
	return xml.Header + string(data)
}
