package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

var errorWrongDataFormat = errors.New("Wrong data format")

func (ds *DaySteps) Parse(datastring string) (err error) {

	substrings := strings.Split(datastring, ",")

	if len(substrings) != 2 {
		return errorWrongDataFormat
	}

	steps, err := strconv.Atoi(substrings[0])

	if err != nil {
		return errorWrongDataFormat
	}

	if steps <= 0 {
		return errorWrongDataFormat
	}

	ds.Steps = steps

	duration, err := time.ParseDuration(substrings[1])

	if err != nil || duration <= 0 {
		return errorWrongDataFormat
	}

	ds.Duration = duration

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 || ds.Duration <= 0 {
		return "", errorWrongDataFormat
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		err = fmt.Errorf("Something wrong with day action info: %w", err)
		log.Println(err)
		return "", err
	}

	if calories <= 0 {
		return "", errorWrongDataFormat
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil

}
