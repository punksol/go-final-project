package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const days = "d"
const year = "y"
const weekend = "w"
const month = "m"
const dateForm = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	interval := 0
	s := strings.Split(repeat, " ")
	switch s[0] {
	case days:
		if len(s) != 2 {
			return "", errors.New("expected 2 arguments")
		}
		if s[1] != "" {
			i, err := strconv.Atoi(s[1])
			if err != nil {
				return "", err
			}
			if i > 400 || i <= 0 {
				return "", errors.New("not correct second argument")
			}
			interval = i

		} else {
			return "", errors.New("expected 2 arguments")
		}

		date, err := time.Parse(dateForm, dstart)
		if err != nil {
			return "", err
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateForm), nil
	case year:
		if len(s) != 1 {
			return "", errors.New("expected 1 argument")
		}
		date, err := time.Parse(dateForm, dstart)
		if err != nil {
			return "", err
		}

		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateForm), nil
	//case weekend:

	//case month:

	default:
		return "", errors.New("not correct first argument")
	}

	//return date.Format(dateForm), nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDateHandler(w http.ResponseWriter, r *http.Request){
	date := r.URL.Query().Get("date")
	now := r.URL.Query().Get("now")
	repeat := r.URL.Query().Get("repeat")
	if now == ""{
		now = time.Now().Format(dateForm)
	}

	dateNow, err := time.Parse(dateForm, now)
	if err != nil{
		http.Error(w,err.Error(), http.StatusBadRequest)
		return
	}
	s,err := NextDate(dateNow, date, repeat)
	if err != nil{
		http.Error(w,err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(s))

}