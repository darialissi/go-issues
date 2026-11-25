package marshal

import "encoding/json"

type User struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func ExtractEmail(jsonStr string) string {
	var u User
	if err := json.Unmarshal([]byte(jsonStr), &u); err != nil {
		return ""
	}
	return u.Email
}
