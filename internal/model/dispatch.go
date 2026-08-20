package model

type Dispatch struct {
	ID, State  string
	Generation int
	Events     int
}

func (d *Dispatch) Clone() *Dispatch {
	if d == nil {
		return nil
	}
	cp := *d
	return &cp
}
func (d *Dispatch) CanDeliver(gen int) bool {
	if d == nil || d.State != "running" {
		return false
	}
	return d.Generation == gen
}
func (d *Dispatch) Cancel() {
	if d == nil || d.State != "running" {
		return
	}
	d.State = "canceled"
	d.Generation++
	d.Events++
}
func (d *Dispatch) ApplyDelivery(gen int) bool {
	if !d.CanDeliver(gen) {
		return false
	}
	d.State = "completed"
	d.Events++
	return true
}
