package network

type FireUpdate struct {
    FireID    string `json:"fireId"`
    X         int    `json:"x"`
    Y         int    `json:"y"`
    Intensity int    `json:"intensity"`
}