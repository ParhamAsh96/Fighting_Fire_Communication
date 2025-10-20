package grid

const MaxWaterPerTimestep = 5

type WaterSupply struct {
    Remaining int
}

func NewWaterSupply() *WaterSupply {
    return &WaterSupply{Remaining: MaxWaterPerTimestep}
}

func (ws *WaterSupply) RequestWater(request int) int {
    if ws.Remaining <= 0 {
        return 0
    }
    if request > ws.Remaining {
        request = ws.Remaining
    }
    ws.Remaining -= request
    return request
}

func (ws *WaterSupply) Reset() {
    ws.Remaining = MaxWaterPerTimestep
}
