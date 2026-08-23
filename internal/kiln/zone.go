package kiln

import (
	"sort"

	"github.com/lacsar712/kilnfeed/internal/model"
)

type ZoneRegistry struct {
	order []model.ZoneID
	index map[model.ZoneID]model.ZoneReading
}

func NewZoneRegistry(ids []model.ZoneID) *ZoneRegistry {
	zr := &ZoneRegistry{
		order: append([]model.ZoneID(nil), ids...),
		index: make(map[model.ZoneID]model.ZoneReading),
	}
	sort.Slice(zr.order, func(i, j int) bool { return zr.order[i].String() < zr.order[j].String() })
	return zr
}

func (zr *ZoneRegistry) Update(r model.ZoneReading) {
	zr.index[r.Zone] = r
}

func (zr *ZoneRegistry) All() []model.ZoneReading {
	out := make([]model.ZoneReading, 0, len(zr.order))
	for _, id := range zr.order {
		if r, ok := zr.index[id]; ok {
			out = append(out, r)
		}
	}
	return out
}

func (zr *ZoneRegistry) MinTemp() float64 {
	var min float64
	first := true
	for _, r := range zr.index {
		if first || r.C < min {
			min = r.C
			first = false
		}
	}
	return min
}

func (zr *ZoneRegistry) AllAbove(targetC float64) bool {
	if len(zr.index) == 0 {
		return false
	}
	for _, r := range zr.index {
		if r.C < targetC {
			return false
		}
	}
	return true
}

func (zr *ZoneRegistry) Gradient() float64 {
	if len(zr.index) < 2 {
		return 0
	}
	temps := make([]float64, 0, len(zr.index))
	for _, r := range zr.index {
		temps = append(temps, r.C)
	}
	sort.Float64s(temps)
	return temps[len(temps)-1] - temps[0]
}

func BuildDefaultZones(kiln model.KilnID, count int) ([]model.ZoneID, error) {
	if count <= 0 {
		return nil, model.ErrInvalidID
	}
	out := make([]model.ZoneID, count)
	for i := 0; i < count; i++ {
		z, err := model.ParseZoneID(kiln, i)
		if err != nil {
			return nil, err
		}
		out[i] = z
	}
	return out, nil
}
