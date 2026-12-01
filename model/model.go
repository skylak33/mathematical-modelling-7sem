package model

import (
	"fmt"
	"math"
)

type Parameters struct {
	Alpha float64 // Скорость размножения жертв.
	Beta  float64 // Скорость вымирания хищников.
	C     float64 // Потери жертв при встречах с хищниками.
	D     float64 // Рост хищников за счёт жертв.
	A     float64 // Конкуренция жертв
}

type State struct {
	N float64 // Жертвы.
	M float64 // Хищники.
}

type Point struct {
	T float64
	State
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func (p Parameters) Validate() error {
	for _, v := range []struct {
		name string
		x    float64
	}{{"alpha", p.Alpha}, {"beta", p.Beta}, {"c", p.C}, {"d", p.D}} {
		if !finite(v.x) || v.x <= 0 {
			return fmt.Errorf("%s: требуется конечное число > 0", v.name)
		}
	}
	if !finite(p.A) || p.A < 0 {
		return fmt.Errorf("a: требуется конечное число >= 0")
	}
	return nil
}

// Правые части уравнений (1) и (6):
// dN/dt = (alpha - c*M - a*N)*N, dM/dt = (-beta + d*N)*M.
func (p Parameters) Derivative(s State) State {
	return State{
		// (размножение - сьеденные - конкуренция)
		N: (p.Alpha - p.C*s.M - p.A*s.N) * s.N,
		// (-от старости + наелись жертв)
		M: (-p.Beta + p.D*s.N) * s.M,
	}
}

// Равновесие сосуществования: N* = beta/d, M* = (alpha - a*N*)/c.
func (p Parameters) Coexistence() (State, bool) {
	s := State{N: p.Beta / p.D}
	s.M = (p.Alpha - p.A*s.N) / p.C
	return s, finite(s.N) && finite(s.M) && s.N > 0 && s.M > 0
}

// Первый интеграл: H = beta*ln(N) - d*N + alpha*ln(M) - c*M (с. 172).
// Только при A = 0 и  N, M > 0.
func (p Parameters) FirstIntegral(s State) (float64, bool) {
	if p.A != 0 || s.N <= 0 || s.M <= 0 {
		return 0, false
	}
	v := p.Beta*math.Log(s.N) - p.D*s.N + p.Alpha*math.Log(s.M) - p.C*s.M
	return v, finite(v)
}

func shifted(s, k State, h float64) State {
	return State{N: s.N + h*k.N, M: s.M + h*k.M}
}

func validState(s State) bool {
	return finite(s.N) && finite(s.M) && s.N >= 0 && s.M >= 0
}

// Рунге - Кутта 4-го порядка (Господи Благослови Олемского Игоря Владимировича).
func (p Parameters) rk4(s State, h float64) (State, bool) {
	k1 := p.Derivative(s)
	s2 := shifted(s, k1, h/2)
	if !validState(s2) {
		return State{}, false
	}
	k2 := p.Derivative(s2)
	s3 := shifted(s, k2, h/2)
	if !validState(s3) {
		return State{}, false
	}
	k3 := p.Derivative(s3)
	s4 := shifted(s, k3, h)
	if !validState(s4) {
		return State{}, false
	}
	k4 := p.Derivative(s4)
	next := State{
		N: s.N + h*(k1.N+2*k2.N+2*k3.N+k4.N)/6,
		M: s.M + h*(k1.M+2*k2.M+2*k3.M+k4.M)/6,
	}
	return next, validState(next)
}

const maxSteps = 1e9 + 7

func (p Parameters) Simulate(initial State, end, step float64) ([]Point, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if !validState(initial) {
		return nil, fmt.Errorf("начальные численности должны быть конечными и >= 0")
	}
	if !finite(end) || end < 0 || !finite(step) || step <= 0 {
		return nil, fmt.Errorf("требуются конечные t >= 0 и dt > 0")
	}
	count := math.Ceil(end / step)
	if end > 0 && count == 0 {
		count = 1
	}
	if !finite(count) || count > maxSteps {
		return nil, fmt.Errorf("слишком много шагов:  увеличьте dt или уменьшите t", maxSteps)
	}
	steps := int(count)
	points := make([]Point, 1, steps+1)
	points[0] = Point{T: 0, State: initial}
	for i := 1; i <= steps; i++ {
		t := math.Min(float64(i)*step, end)
		previous := points[len(points)-1]
		if previous.T == end {
			break
		}
		h := t - previous.T
		if h <= 0 {
			return nil, fmt.Errorf("dt слишком мал для представления времени")
		}
		next, ok := p.rk4(previous.State, h)
		if !ok {
			return nil, fmt.Errorf("неустойчивый шаг около t=%g: отрицательная численность или переполнение; уменьшите dt", previous.T)
		}
		points = append(points, Point{T: t, State: next})
	}
	return points, nil
}
