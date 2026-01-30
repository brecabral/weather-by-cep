package entity

type Weather float32

func (w Weather) ToF() float32 {
	return (float32(w) * 1.8) + 32
}

func (w Weather) ToK() float32 {
	return float32(w) + 273
}
