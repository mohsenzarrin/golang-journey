package errors

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Time struct {
	hour, minute, second int
}
type TimeParserError struct {
	errorMsg        string
	inputCauseError string
}

func (t *TimeParserError) Error() string {
	return fmt.Sprintf("%v , %v", t.errorMsg, t.inputCauseError)
}
func ParseTime(yourTime string) (Time, error) {
	if yourTime == "" {
		return Time{}, errors.New("time str is empty")
	}
	items := strings.Split(yourTime, ":")
	if len(items) != 3 {
		return Time{}, &TimeParserError{errorMsg: "time format is incorrect", inputCauseError: yourTime}
	} else {
		hour, error := strconv.Atoi(items[0])
		if error != nil {
			return Time{}, &TimeParserError{fmt.Sprintf("error parsing hour %v", items[0]), yourTime}
		}
		minute, error := strconv.Atoi(items[1])
		if error != nil {
			return Time{}, &TimeParserError{fmt.Sprintf("error parsing minute %v", items[1]), yourTime}
		}
		second, error := strconv.Atoi(items[2])
		if error != nil {
			return Time{}, &TimeParserError{fmt.Sprintf("error parsing second %v", items[2]), yourTime}
		}
		if hour > 23 || hour < 0 {
			return Time{}, &TimeParserError{fmt.Sprintf("hour should be between %v and %v", 0, 23), fmt.Sprintf("your value for hour is %v", hour)}
		}
		if minute > 59 || minute < 0 {
			return Time{}, &TimeParserError{fmt.Sprintf("minute should be between %v and %v", 0, 59), fmt.Sprintf("your value for minute is %v", minute)}
		}
		if second > 59 || second < 0 {
			return Time{}, &TimeParserError{fmt.Sprintf("second should be between %v and %v", 0, 59), fmt.Sprintf("your value for second is %v", second)}
		}
		return Time{hour, minute, second}, nil
	}
}
