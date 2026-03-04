package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	//get slice from string
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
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
	t.Steps = steps

	//get type of activity from string
	typeAct := slice[1]
	t.TrainingType = typeAct

	//get time of activity from string
	stepsDuration, err := time.ParseDuration(slice[2])
	if err != nil {
		return err
	}
	if stepsDuration <= 0 {
		return errors.New("invalid stepsDuration")
	}
	t.Duration = stepsDuration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	//get distance
	distance := spentenergy.Distance(t.Steps, t.Height)

	//get meanSpeed
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	//get calories based on the type of activity
	var err error
	var numberCalories float64
	switch t.TrainingType {
	case "Ходьба":
		numberCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		numberCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		err = errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	//get strings
	result := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, meanSpeed, numberCalories)

	return result, nil
}
