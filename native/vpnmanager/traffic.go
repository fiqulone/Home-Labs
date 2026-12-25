package main

import (
	"strconv"
	"time"
)

type Bucket struct {
	Label      string `json:"label"`
	Down       int64  `json:"down"`
	Up         int64  `json:"up"`
	WGDown     int64  `json:"wgDown"`
	WGUp       int64  `json:"wgUp"`
	OVDown     int64  `json:"ovDown"`
	OVUp       int64  `json:"ovUp"`
	LegacyDown int64  `json:"legacyDown"`
	LegacyUp   int64  `json:"legacyUp"`
}

var days = []string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
var months = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func traffic(st *Store, key, rng string, now time.Time) []Bucket {
	var out []Bucket
	add := func(label string, from, to time.Time) {
		wgD, wgU := st.SumProto(key, "wg", from.Unix(), to.Unix())
		ovD, ovU := st.SumProto(key, "ov", from.Unix(), to.Unix())
		oldD, oldU := st.SumProto(key, "legacy", from.Unix(), to.Unix())
		out = append(out, Bucket{Label: label, Down: wgD + ovD + oldD, Up: wgU + ovU + oldU, WGDown: wgD, WGUp: wgU, OVDown: ovD, OVUp: ovU, LegacyDown: oldD, LegacyUp: oldU})
	}
	today := dayStart(now)
	switch rng {
	case "24h":
		start := now.Truncate(time.Hour).Add(-23 * time.Hour)
		for i := 0; i < 12; i++ {
			from := start.Add(time.Duration(i*2) * time.Hour)
			add(from.Format("15"), from, from.Add(2*time.Hour))
		}
	case "30d":
		for i := 0; i < 6; i++ {
			from := today.AddDate(0, 0, -29+i*5)
			add(strconv.Itoa(from.Day())+" "+months[from.Month()-1], from, from.AddDate(0, 0, 5))
		}
	default:
		for i := 6; i >= 0; i-- {
			from := today.AddDate(0, 0, -i)
			add(days[from.Weekday()], from, from.AddDate(0, 0, 1))
		}
	}
	return out
}
