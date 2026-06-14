package service

import "time"

func CalculateAge(dob time.Time, asOf time.Time) int {
	dob = dob.In(time.UTC)
	asOf = asOf.In(time.UTC)

	age := asOf.Year() - dob.Year()
	birthdayThisYear := time.Date(asOf.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, time.UTC)
	if asOf.Before(birthdayThisYear) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}
