package dice

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
)

func TestParse(t *testing.T) {
	good := map[string]Dice{
		"d20":    {Count: 1, Sides: 20, Bonus: 0},
		"2d6":    {Count: 2, Sides: 6, Bonus: 0},
		"1D8+3":  {Count: 1, Sides: 8, Bonus: 3},
		" 4d6-1": {Count: 4, Sides: 6, Bonus: -1},
		"5":      {Count: 0, Sides: 0, Bonus: 5},
		"-2":     {Count: 0, Sides: 0, Bonus: -2},
	}
	for in, want := range good {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "d", "0d6", "1001d6", "2d1", "xd6", "2d6+", "2d6+x"} {
		if _, err := Parse(in); !errors.Is(err, ErrBadExpr) {
			t.Errorf("Parse(%q) err = %v; want ErrBadExpr", in, err)
		}
	}
}

func TestRollBounds(t *testing.T) {
	d := MustParse("3d6+2")
	for range 1000 {
		r := d.Roll()
		if n := r.Int(); n < 5 || n > 20 || len(r.Terms) != 1 || len(r.Terms[0].Rolls) != 3 {
			t.Fatalf("roll out of range: %v", r)
		}
	}
}

func TestEval(t *testing.T) {
	for in, want := range map[string]string{
		"1+2*3":       "7",
		"(1+2)*3":     "9",
		"7/2":         "3",
		"7/2.0":       "3.5",
		"2 > 1":       "true",
		"d20 - d20+0": "",
	} {
		r, err := Eval(in)
		if err != nil {
			t.Errorf("Eval(%q): %v", in, err)
			continue
		}
		if want != "" && r.Value.String() != want {
			t.Errorf("Eval(%q) = %v; want %s", in, r.Value, want)
		}
	}
	for range 1000 {
		r, err := Eval("(2d6 + d4) * 10")
		if n := r.Int(); err != nil || n < 30 || n > 160 || n%10 != 0 || len(r.Terms) != 2 {
			t.Fatalf("Eval = %v, %v", r, err)
		}
	}
	for _, in := range []string{"", "0d6", "2d1", "1001d6", "2d6+", "foo", `"x"`, "d6x"} {
		if _, err := Eval(in); !errors.Is(err, ErrBadExpr) {
			t.Errorf("Eval(%q) err = %v; want ErrBadExpr", in, err)
		}
	}
}

func TestD20Modes(t *testing.T) {
	for range 1000 {
		if c := D20(0, Advantage); c.Natural != max(c.A, c.B) {
			t.Fatalf("adv kept %d from %d, %d", c.Natural, c.A, c.B)
		}
		if c := D20(0, Disadvantage); c.Natural != min(c.A, c.B) {
			t.Fatalf("dis kept %d from %d, %d", c.Natural, c.A, c.B)
		}
	}
}

func TestFloorReroll(t *testing.T) {
	for range 200 {
		r := Dice{Count: 2, Sides: 6, Floor: 3}.Roll()
		for _, v := range r.Terms[0].Rolls {
			if v < 3 {
				t.Fatalf("floor 3 rolled %v", r)
			}
		}
		if n := r.Int(); n < 6 || n > 12 {
			t.Fatalf("2d6 floor 3 total %d", n)
		}
	}
}

func TestWithSeededSource(t *testing.T) {
	roll := func() (int, int, int) {
		rng := rand.New(rand.NewPCG(1, 2))
		return MustParse("4d6+1").RollWith(rng).Int(), D20With(rng, 3, Advantage).Total(), DieWith(rng, 12)
	}
	a1, b1, c1 := roll()
	a2, b2, c2 := roll()
	if a1 != a2 || b1 != b2 || c1 != c2 {
		t.Fatalf("same seed differs: %d %d %d vs %d %d %d", a1, b1, c1, a2, b2, c2)
	}
}

func TestSumMean(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	cases := []struct {
		d    Dice
		mean float64
	}{
		{MustParse("2d6+3"), 10},
		{MustParse("7"), 7},
		{Dice{Count: 2, Sides: 6, Reroll: 2}, 2 * (3.5*2/6 + (3+4+5+6)/6.0)},
		{Dice{Count: 1, Sides: 6, Floor: 3}, (3 + 3 + 3 + 4 + 5 + 6) / 6.0},
	}
	for _, c := range cases {
		if got := c.d.Mean(); math.Abs(got-c.mean) > 1e-9 {
			t.Errorf("%v Mean = %v, want %v", c.d, got, c.mean)
		}
		const n = 200000
		sum := 0
		for range n {
			v := c.d.Sum(rng)
			lo, hi := c.d.Count*max(1, c.d.Floor)+c.d.Bonus, c.d.Count*c.d.Sides+c.d.Bonus
			if v < lo || v > hi {
				t.Fatalf("%v Sum = %d out of [%d,%d]", c.d, v, lo, hi)
			}
			sum += v
		}
		if got := float64(sum) / n; math.Abs(got-c.mean) > 0.05 {
			t.Errorf("%v sampled mean %v, want %v", c.d, got, c.mean)
		}
	}
}
