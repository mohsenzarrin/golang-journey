package common

import (
	"encoding/json"
	"log"
	"net/http"
	"p_2/model"

	"github.com/go-playground/validator/v10"
)

/*
| Tag                    | Meaning                                |
| ---------------------- | -------------------------------------- |
| `required`             | value must be present                  |
| `required_if`          | required if another field equals value |
| `required_unless`      | required unless condition met          |
| `required_with`        | required if another field exists       |
| `required_with_all`    | required if all fields exist           |
| `required_without`     | required if another field missing      |
| `required_without_all` | required if all missing                |
| `excluded_if`          | must NOT exist if condition met        |
| `excluded_unless`      | excluded unless condition              |
| `excluded_with`        | excluded with another field            |
| `excluded_with_all`    | excluded with all fields               |
| `excluded_without`     | excluded without another field         |
| `excluded_without_all` | excluded without all fields            |
| `isdefault`            | must be default value                  |

*/
/*
| Tag          | Meaning                    |
| ------------ | -------------------------- |
| `eq`         | equals                     |
| `ne`         | not equal                  |
| `gt`         | greater than               |
| `gte`        | greater or equal           |
| `lt`         | less than                  |
| `lte`        | less or equal              |
| `eqfield`    | equals another field       |
| `nefield`    | not equal another field    |
| `gtfield`    | greater than another field |
| `gtefield`   | ≥ another field            |
| `ltfield`    | less than another field    |
| `ltefield`   | ≤ another field            |
| `eqcsfield`  | cross-struct equals        |
| `necsfield`  | cross-struct not equal     |
| `gtcsfield`  | cross-struct greater       |
| `gtecsfield` | cross-struct ≥             |
| `ltcsfield`  | cross-struct less          |
| `ltecsfield` | cross-struct ≤             |
*/
func ValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + "is required"
	case "max":
		return fe.Field() + " must be less than " + fe.Param()
	case "min":
		return fe.Field() + " must be greater than " + fe.Param()
	case "gte":
		return fe.Field() + " must be greater than " + fe.Param()
	default:
		return "Invalid value"
	}

	//validateMessage:"username must be between 10 and 100"
}

func NullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func NullableInt(v uint32) any {
	if v == 0 {
		return nil
	}
	return v
}

func ResponseWithError(w http.ResponseWriter, status int, errorCode int, errorMsg string) {
	ResponseJson(w, status, model.CustomMessage{
		ErrorCode:    errorCode,
		ErrorMessage: errorMsg,
	})
}
func ResponseJson(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Println("failed to write response:", err)
	}
}
