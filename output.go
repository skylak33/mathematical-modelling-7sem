package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"

	"matmodel/model"
)

func number(v float64) string { return strconv.FormatFloat(v, 'g', 17, 64) }

func saveCSV(path string, p model.Parameters, points []model.Point) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()

	c := csv.NewWriter(f)
	if err := c.Write([]string{"t", "N", "M", "H"}); err != nil {
		return err
	}
	for _, point := range points {
		h := ""
		if value, ok := p.FirstIntegral(point.State); ok {
			h = number(value)
		}
		if err := c.Write([]string{number(point.T), number(point.N), number(point.M), h}); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}

func writeSummary(w io.Writer, p model.Parameters, points []model.Point, step float64, path string) {
	last := points[len(points)-1]
	fmt.Fprintln(w, "Модель хищник - жертва")
	fmt.Fprintf(w, "alpha=%g, beta=%g, c=%g, d=%g, a=%g\n", p.Alpha, p.Beta, p.C, p.D, p.A)
	fmt.Fprintf(w, "Интервал: [0, %g], dt=%g, шагов: %d\n", last.T, step, len(points)-1)
	if eq, ok := p.Coexistence(); ok {
		fmt.Fprintf(w, "Равновесие сосуществования: N*=%g, M*=%g\n", eq.N, eq.M)
	} else {
		fmt.Fprintln(w, "Положительного равновесия сосуществования нет.")
	}
	fmt.Fprintf(w, "Конечные численности: N=%.9g, M=%.9g\n", last.N, last.M)
	writeIntegralDrift(w, p, points)
	fmt.Fprintf(w, "Результаты: %s\n", path)
}

func writeIntegralDrift(w io.Writer, p model.Parameters, points []model.Point) {
	h0, ok := p.FirstIntegral(points[0].State)
	if !ok {
		fmt.Fprintln(w, "Первый интеграл H применим к классической модели при N,M > 0.")
		return
	}
	var drift float64
	for _, point := range points {
		h, ok := p.FirstIntegral(point.State)
		if !ok {
			fmt.Fprintln(w, "Контроль H недоступен: численность достигла машинного нуля.")
			return
		}
		drift = math.Max(drift, math.Abs(h-h0))
	}
	fmt.Fprintf(w, "Максимальное |H(t)-H(0)|: %.3g\n", drift)
}
