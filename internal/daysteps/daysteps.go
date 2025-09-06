package daysteps

import (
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
	if datastring == "" {
		return fmt.Errorf("пустая строка данных")
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неправильный формат данных")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return fmt.Errorf("неправильное количество шагов")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("неправильная продолжительность")
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть больше 0")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if ds.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть больше 0")
	}
	if ds.Weight <= 0 {
		return "", fmt.Errorf("вес должен быть больше 0")
	}
	if ds.Height <= 0 {
		return "", fmt.Errorf("рост должен быть больше 0")
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("продолжительность должна быть больше 0")
	}

	dist := spentenergy.Distance(ds.Steps, float64(ds.Height))
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, float64(ds.Weight), float64(ds.Height), ds.Duration)

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calories,
	)

	return result, nil

}
