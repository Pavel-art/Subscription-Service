package cost

import "time"

// Overlap возвращает пересечение периода подписки [subStart, subEnd] и фильтра [from, to].
// subEnd == nil означает бессрочную подписку; from/to == nil — без ограничения с этой стороны.
func Overlap(subStart time.Time, subEnd *time.Time, from, to *time.Time) (start, end time.Time, ok bool) {
	periodEnd := farFuture
	if subEnd != nil && !subEnd.IsZero() {
		periodEnd = *subEnd
	}

	filterFrom := subStart
	if from != nil && !from.IsZero() {
		filterFrom = *from
	}

	filterTo := periodEnd
	if to != nil && !to.IsZero() {
		filterTo = *to
	}

	overlapStart := subStart
	if filterFrom.After(overlapStart) {
		overlapStart = filterFrom
	}

	overlapEnd := periodEnd
	if filterTo.Before(overlapEnd) {
		overlapEnd = filterTo
	}

	if overlapEnd.Before(overlapStart) {
		return time.Time{}, time.Time{}, false
	}

	return overlapStart, overlapEnd, true
}

// MonthsInclusive считает количество календарных месяцев в интервале [start, end] включительно.
func MonthsInclusive(start, end time.Time) int64 {
	if end.Before(start) {
		return 0
	}

	y1, m1 := start.Year(), int(start.Month())
	y2, m2 := end.Year(), int(end.Month())

	months := (y2-y1)*12 + (m2 - m1) + 1
	if months < 1 {
		return 1
	}
	return int64(months)
}

// SubscriptionTotalCost — price за один месяц × число месяцев пересечения с фильтром.
func SubscriptionTotalCost(monthlyPrice int64, subStart time.Time, subEnd *time.Time, from, to *time.Time) int64 {
	overlapStart, overlapEnd, ok := Overlap(subStart, subEnd, from, to)
	if !ok {
		return 0
	}
	months := MonthsInclusive(overlapStart, overlapEnd)
	return monthlyPrice * months
}

var farFuture = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
