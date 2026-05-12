package utility

import (
	"testing"
)

func TestValidateEmail(t *testing.T) {
	sampleEmail := "abcgmail.com"
	_, b := ValidateEmail(sampleEmail)
	if !b {
		t.Errorf("ValidateEmail(%v) is not valid or problem has accured", sampleEmail)
	}
}
func TestValidateEmailSingle(t *testing.T) {
	sampleEmailData, expectedResult := "abc @gmail", true
	_, result := ValidateEmail(sampleEmailData)
	if result != expectedResult {
		t.Errorf("ValidateEmail(%v) should be %t , result %t", sampleEmailData, true, result)
	}
}

func TestValidateEmailTable(t *testing.T) {
	table := []struct { //anonymous struct
		email          string
		expectedResult bool
	}{
		{"m0h3en.zarrin@gmail.com", true},
		{"sample email@mail", true},
	}
	for _, data := range table {
		_, result := ValidateEmail(data.email)
		if !result {
			t.Log("there is a problem")
			t.Errorf("ValidateEmail(%v),expected result %t , result is %t", data.email, data.expectedResult, result)
		}
	}
}
