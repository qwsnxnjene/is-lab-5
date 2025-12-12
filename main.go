package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type FuzzySet struct {
	Name            string
	Start, Mid, End float64
}

type Variable struct {
	Name  string
	Value float64
	Sets  map[string]FuzzySet
}

type Rule struct {
	InVar, InSet, OutVar, OutSet string
}

func main() {
	kbData, _ := os.ReadFile("kb.txt")
	kbLines := strings.Split(string(kbData), "\n")

	varsData, _ := os.ReadFile("vars.txt")
	varsLines := strings.Split(string(varsData), "\n")

	vars := make(map[string]*Variable)
	for _, line := range varsLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 14 {
			continue
		}
		varName := parts[0]
		value, _ := strconv.ParseFloat(parts[1], 64)
		v := &Variable{Name: varName, Value: value, Sets: make(map[string]FuzzySet)}
		for i := 0; i < 3; i++ {
			offset := 2 + i*4
			setName := parts[offset]
			start, _ := strconv.ParseFloat(parts[offset+1], 64)
			mid, _ := strconv.ParseFloat(parts[offset+2], 64)
			end, _ := strconv.ParseFloat(parts[offset+3], 64)
			v.Sets[setName] = FuzzySet{Name: setName, Start: start, Mid: mid, End: end}
		}
		vars[varName] = v
	}

	var rules []Rule
	for _, line := range kbLines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 5 || parts[2] != "=>" {
			continue
		}
		rule := Rule{InVar: parts[0], InSet: parts[1], OutVar: parts[3], OutSet: parts[4]}
		rules = append(rules, rule)
	}

	var outputVar *Variable
	for _, v := range vars {
		if v.Value == 0 {
			outputVar = v
			break
		}
	}
	if outputVar == nil {
		fmt.Println("нет выходных переменных")
		return
	}

	acts := make(map[string]float64)

	for _, rule := range rules {
		inVar, exists := vars[rule.InVar]
		if !exists || inVar.Value == 0 {
			continue
		}
		outVar, exists := vars[rule.OutVar]
		if !exists || outVar.Value != 0 {
			continue
		}

		inSet := inVar.Sets[rule.InSet]
		activation := membership(inSet, inVar.Value)

		if activation > 0 {
			current := acts[rule.OutSet]
			if activation > current {
				acts[rule.OutSet] = activation
			}
		}
	}

	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, fs := range outputVar.Sets {
		minX = math.Min(minX, fs.Start)
		maxX = math.Max(maxX, fs.End)
	}
	if minX >= maxX || len(acts) == 0 {
		fmt.Println("неправильный диапазон либо не найдена активация")
		return
	}

	const numSteps = 10000
	step := (maxX - minX) / float64(numSteps)
	sumYM := 0.0
	sumM := 0.0

	for i := 0; i < numSteps; i++ {
		x := minX + step*(float64(i)+0.5)
		mu := 0.0
		for outSet, act := range acts {
			fs, exists := outputVar.Sets[outSet]
			if !exists {
				continue
			}
			muRule := math.Min(act, membership(fs, x))
			if muRule > mu {
				mu = muRule
			}
		}
		sumYM += x * mu * step
		sumM += mu * step
	}

	if sumM == 0 {
		fmt.Println("нет активации")
	} else {
		result := sumYM / sumM
		fmt.Printf("вывод %s: %.2f\n", outputVar.Name, result)
	}
}

func membership(fs FuzzySet, x float64) float64 {
	if x < fs.Start || x > fs.End {
		return 0.0
	}
	if fs.Start == fs.Mid {
		if fs.Mid == fs.End {
			if x == fs.Start {
				return 1.0
			}
			return 0.0
		}
		return (fs.End - x) / (fs.End - fs.Mid)
	}
	if fs.Mid == fs.End {
		return (x - fs.Start) / (fs.Mid - fs.Start)
	}

	if x <= fs.Mid {
		return (x - fs.Start) / (fs.Mid - fs.Start)
	}
	return (fs.End - x) / (fs.End - fs.Mid)
}
