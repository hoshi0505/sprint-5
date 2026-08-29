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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

var (
	errCountSteps             = errors.New("the number of steps must be greater than 0")
	errDurationMustBePositive = errors.New("the duration must be positive")
	errQuantityActivityData   = errors.New("incorrect number of parameters")
)

func (ds *DaySteps) Parse(dataString string) (err error) {
	activityData := strings.Split(dataString, ",")

	if len(activityData) != 2 {
		return errQuantityActivityData
	}

	steps, err := strconv.Atoi(activityData[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return errCountSteps
	}

	duration, err := time.ParseDuration(activityData[1])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return errDurationMustBePositive
	}

	ds.Duration = duration
	ds.Steps = steps

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	template := "Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n"

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(template, ds.Steps, distance, calories), nil
}
