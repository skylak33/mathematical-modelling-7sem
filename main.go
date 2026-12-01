package main

import (
	"fmt"
	"os"
	"path/filepath"

	"matmodel/model"
)

func run() error {
	p := model.Parameters{
		Alpha: 1,    // Рождаемость жертв.
		Beta:  0.5,  // Смертность хищников.
		C:     0.1,  // Влияние хищников на жертв.
		D:     0.05, // Влияние жертв на хищников.
		A:     0,    // 0 - классическая модель; > 0 - логистическая.
	}
	initial := model.State{N: 40, M: 9} // Начальные численности жертв и хищников.
	end := 60.0                         // Конечное время.
	step := 0.01                        // Шаг Рунге - Кутты 4-го порядка.
	out := "output"

	points, err := p.Simulate(initial, end, step)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	path := filepath.Join(out, "result.csv")
	if err := saveCSV(path, p, points); err != nil {
		return err
	}
	writeSummary(os.Stdout, p, points, step, path)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}
