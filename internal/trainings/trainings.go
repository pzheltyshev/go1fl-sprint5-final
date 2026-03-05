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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

var errorWrongInputData = errors.New("Wrong input data")
var errorWrongFormat = errors.New("Wrong format")
var errorWrongActionInfo = errors.New("Can't compute action info")

func (t *Training) Parse(datastring string) (err error) {

	substrings := strings.Split(datastring, ",")

	if len(substrings) != 3 {
		return errorWrongInputData
	}

	steps, err := strconv.Atoi(substrings[0])

	if err != nil || steps <= 0 {
		return errorWrongFormat
	}

	t.Steps = steps

	activityType := substrings[1]

	if activityType == "" {
		return errorWrongFormat
	}

	t.TrainingType = activityType

	duration, err := time.ParseDuration(substrings[2])

	if err != nil || duration <= 0 {
		return errorWrongFormat
	}

	t.Duration = duration

	return nil

}

func (t Training) ActionInfo() (string, error) {

	dist := spentenergy.Distance(t.Steps, t.Height)

	if dist <= 0 {
		return "", errorWrongActionInfo
	}

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	if speed <= 0 {
		return "", errorWrongActionInfo
	}

	var ccal float64
	var err error

	switch t.TrainingType {
	case "Ходьба":

		ccal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			return "", err
		}
	case "Бег":

		ccal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, speed, ccal)

	return info, nil

}
