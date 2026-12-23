package main

// Numbers, sizes and dates on the user dashboard, in English or Persian
// (Persian digits, Jalali calendar).

import (
	"fmt"
	"strings"
	"time"
)

// gregorianToJalali converts a Gregorian date to the Jalali (Solar Hijri) one.
func gregorianToJalali(gy, gm, gd int) (int, int, int) {
	gdm := [12]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2 = gy + 1
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
	jy := -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	var jm, jd int
	if days < 186 {
		jm, jd = 1+days/31, 1+days%31
	} else {
		jm, jd = 7+(days-186)/30, 1+(days-186)%30
	}
	return jy, jm, jd
}

var jalaliMonths = [12]string{"فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"}

// faNum writes ASCII digits as Persian ones and "." as the Persian
// decimal separator when it sits between digits.
func faNum(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		switch {
		case c >= '0' && c <= '9':
			b.WriteRune('۰' + (c - '0'))
		case c == '.' && i > 0 && i+1 < len(r) && r[i-1] >= '0' && r[i-1] <= '9' && r[i+1] >= '0' && r[i+1] <= '9':
			b.WriteRune('٫')
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// dfmt formats for one page language.
type dfmt struct {
	fa  bool
	loc *time.Location
}

func (f dfmt) num(s string) string {
	if f.fa {
		return faNum(s)
	}
	return s
}

func (f dfmt) int(n int) string { return f.num(fmt.Sprint(n)) }

var (
	unitsEN = [5]string{"B", "KB", "MB", "GB", "TB"}
	unitsFA = [5]string{"بایت", "کیلوبایت", "مگابایت", "گیگابایت", "ترابایت"}
)

// bytesParts: "569", "MB"; two decimals under 100 ("63.79", "9.44"),
// none from 100 up ("569", "505").
func (f dfmt) bytesParts(n int64) (string, string) {
	if n < 0 {
		n = 0
	}
	v, i := float64(n), 0
	for v >= 1024 && i < 4 {
		v /= 1024
		i++
	}
	s := ""
	switch {
	case i == 0:
		s = fmt.Sprint(n)
	case v >= 100:
		s = fmt.Sprintf("%.0f", v)
	default:
		s = fmt.Sprintf("%.2f", v)
	}
	u := unitsEN[i]
	if f.fa {
		u = unitsFA[i]
	}
	return f.num(s), u
}

func (f dfmt) bytes(n int64) string {
	a, b := f.bytesParts(n)
	return a + " " + b
}

// gb: a fixed-unit size such as "10.00 GB" for totals.
func (f dfmt) total(n int64) string {
	if n >= 1<<30 {
		u := "GB"
		if f.fa {
			u = unitsFA[3]
		}
		return f.num(fmt.Sprintf("%.2f", float64(n)/(1<<30))) + " " + u
	}
	return f.bytes(n)
}

// date: "2027-01-07", or "۱۷ دی ۱۴۰۵" in Persian.
func (f dfmt) date(t time.Time) string {
	t = t.In(f.loc)
	if !f.fa {
		return t.Format("2006-01-02")
	}
	y, m, d := gregorianToJalali(t.Year(), int(t.Month()), t.Day())
	return f.int(d) + " " + jalaliMonths[m-1] + " " + f.int(y)
}

// dayOfMonth: the x-axis label of a chart day.
func (f dfmt) dayOfMonth(t time.Time) string {
	t = t.In(f.loc)
	if !f.fa {
		return t.Format("02")
	}
	_, _, d := gregorianToJalali(t.Year(), int(t.Month()), t.Day())
	return f.num(fmt.Sprintf("%02d", d))
}
