// Package seed tiene las tareas iniciales de la casa. Se copian a la base
// cuando se crea un hogar; después todo se edita desde la app.
package seed

import (
	"time"

	"casa/internal/schedule"
)

// Task es una tarea inicial. PerUser = se crea una copia asignada a cada
// persona (ej. "Limpiar mi cuarto").
type Task struct {
	Name         string
	Instructions string
	Points       int
	Schedule     schedule.Schedule
	PerUser      bool
}

func every(n int) schedule.Schedule {
	return schedule.Schedule{Kind: schedule.Interval, EveryDays: n}
}

var (
	entreSemana = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	finDeSemana = []time.Weekday{time.Saturday, time.Sunday}
)

// Tasks: lista inicial de una casa típica. Los puntos (1–10) son una
// propuesta según el esfuerzo. Cada hogar la ajusta desde la app.
var Tasks = []Task{
	{Name: "Barrer la casa", Points: 1,
		Schedule: schedule.Schedule{Kind: schedule.TimesPerDay, TimesPerDay: 2}},
	{Name: "Trapear la casa", Points: 3,
		Instructions: "Agua caliente + vinagre + aromatizante.",
		Schedule:     every(1)}, // diario
	{Name: "Limpiar cristales y ventanas", Points: 2, Schedule: every(7)},
	{Name: "Lavar ropa", Points: 3,
		Schedule: schedule.Schedule{Kind: schedule.Interval, EveryDays: 3, GraceDays: 1}},
	{Name: "Regar las plantas", Points: 1,
		Instructions: "Depende del clima: si hace mucho calor, revisar antes.",
		Schedule:     every(20)},
	{Name: "Limpiar las hojas de las plantas", Points: 1, Schedule: every(15)},
	{Name: "Limpiar las cosas de madera", Points: 2, Schedule: every(14)},
	{Name: "Lavar el baño", Points: 4, Schedule: every(15)},
	{Name: "Lavar los lavaderos", Points: 2,
		Schedule: schedule.Schedule{Kind: schedule.Windows, Windows: [][]time.Weekday{finDeSemana}}},
	{Name: "Limpiar cuarto", Points: 3, Schedule: every(30), PerUser: true}, // → "Limpiar cuarto de <nombre>"
	{Name: "Barrer el pasillo de afuera", Points: 1, Schedule: every(20)},
	{Name: "Lavar las sábanas", Points: 2, Schedule: every(14)},
	{Name: "Lavar las fundas de almohada", Points: 1, Schedule: every(7)},
	{Name: "Bañar a la mascota", Points: 3, Schedule: every(7)},
	{Name: "Lavar la estufa completa", Points: 3, Schedule: every(7)},
	{Name: "Limpiar el microondas", Points: 1, Schedule: every(21)},
	{Name: "Limpiar los muebles de la cocina", Points: 3, Schedule: every(30)},
	{Name: "Bajar la basura", Points: 1,
		Instructions: "Una vez entre semana y otra el fin de semana.",
		Schedule:     schedule.Schedule{Kind: schedule.Windows, Windows: [][]time.Weekday{entreSemana, finDeSemana}}},
	{Name: "Lavar el cubre sofá", Points: 2, Schedule: every(60)},
	{Name: "Limpiar el refri", Points: 3, Schedule: every(30)},
	{Name: "Limpieza extra (algo se ve sucio)", Points: 1,
		Schedule: schedule.Schedule{Kind: schedule.OnDemand}},
}
