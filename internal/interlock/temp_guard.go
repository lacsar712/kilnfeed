package interlock

import "github.com/lacsar712/kilnfeed/internal/model"

func CheckKilnOvertemp(celsius, limit float64) error {
	if celsius > limit {
		return model.ErrKilnTemp
	}
	return nil
}
