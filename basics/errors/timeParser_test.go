package errors

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseTime(t *testing.T) {
	myTime := "02:21:"
	//myTime = ""
	time, err := ParseTime(myTime)
	if err != nil {
		//var validationEmailError *TimeParserError
		var validationEmailError = TimeParserError{"error parsing second ", myTime}
		var err2 = errors.New("time str is empty")
		//if errors.As(err, &validationEmailError) {
		if errors.Is(err, &validationEmailError) {
			t.Errorf("(TimeParserError),time %v is invalid ,cause %v", validationEmailError, err)
		} else if errors.Is(err, err2) {
			t.Errorf("(errros 2 , invalid ....")
		} else {
			t.Errorf("(errors) , invalid format or time is empty")
		}
	}
	fmt.Printf("hour :%v, minute :%v, second :%v", time.hour, time.minute, time.second)
}
