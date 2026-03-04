package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	//get slice from string
	slice := strings.Split(datastring, ",")
	if len(slice) != 2 {
		return errors.New("invalid line")
	}

	//get steps from string
	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid steps")
	}
	ds.Steps = steps

	//get time of activity from string
	stepsDuration, err := time.ParseDuration(slice[1])
	if err != nil {
		return err
	}
	if stepsDuration <= 0 {
		return errors.New("invalid time")
	}
	ds.Duration = stepsDuration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	///get distance
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	//get calories based on the type of activity
	numberCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	//get strings
	result := fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n",
		ds.Steps, distance, numberCalories)

	return result, nil
}
