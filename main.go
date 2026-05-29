// Учебная практика — генетический алгоритм
// Вариант 9: I(А) + II(A, C) + III(C, E) + IV(A, E, L) + V(A, H) + VI(A) + VII(А)
// Целевая функция: max f(x) = x^2 + 0.1*x - 23  на интервале x ∈ {9,10,11,12,13,14}
// Реализация на Go.
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

var validX = []int{9, 10, 11, 12, 13, 14}

const bits = 3

var decodeMap = map[string]int{
	"000": 9, "001": 10, "010": 11,
	"011": 12, "100": 13, "101": 14,
}

var encodeMap = map[int]string{
	9: "000", 10: "001", 11: "010",
	12: "011", 13: "100", 14: "101",
}

func f(x int) float64 {
	fx := float64(x)
	return fx*fx + 0.1*fx - 23.0
}

func fitness(x int) float64 {
	return f(x) + 1.0
}

func fixBinary(b string) string {
	if _, ok := decodeMap[b]; ok {
		return b
	}
	switch b {
	case "110":
		return "100"
	case "111":
		return "101"
	}
	return "101"
}

func encode(x int) string { return encodeMap[x] }
func decode(b string) int { return decodeMap[b] }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func createPopulationBlanket(popSize int, rng *rand.Rand) []string {
	pop := make([]string, popSize)
	for i := 0; i < popSize; i++ {
		if i < len(validX) {
			pop[i] = encode(validX[i])
		} else {
			pop[i] = encode(validX[rng.Intn(len(validX))])
		}
	}
	rng.Shuffle(popSize, func(i, j int) { pop[i], pop[j] = pop[j], pop[i] })
	return pop
}

func createPopulationFocus(popSize int, rng *rand.Rand) []string {
	weights := []int{5, 10, 15, 20, 25, 25}
	total := 0
	for _, w := range weights {
		total += w
	}
	pop := make([]string, popSize)
	for i := 0; i < popSize; i++ {
		r := rng.Intn(total)
		acc := 0
		for j, w := range weights {
			acc += w
			if r < acc {
				pop[i] = encode(validX[j])
				break
			}
		}
	}
	return pop
}

func selectionElite(pop []string) []string {
	n := len(pop)
	type pair struct {
		score float64
		ind   string
	}
	scored := make([]pair, n)
	for i, ind := range pop {
		scored[i] = pair{fitness(decode(ind)), ind}
	}
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})
	half := n / 2
	if half < 1 {
		half = 1
	}
	parents := make([]string, n)
	for i := 0; i < n; i++ {
		parents[i] = scored[i%half].ind
	}
	return parents
}

func selectionInbreeding(pop []string, rng *rand.Rand) []string {
	n := len(pop)
	parents := make([]string, 0, n)
	for i := 0; i < n; i += 2 {
		idx1 := rng.Intn(n)
		x1 := decode(pop[idx1])
		bestIdx := -1
		bestDist := -1
		for j := 0; j < n; j++ {
			if j == idx1 {
				continue
			}
			d := abs(decode(pop[j]) - x1)
			if bestIdx == -1 || d < bestDist {
				bestDist = d
				bestIdx = j
			}
		}
		parents = append(parents, pop[idx1])
		if i+1 < n {
			parents = append(parents, pop[bestIdx])
		}
	}
	return parents
}

func crossoverA(p1, p2 string, rng *rand.Rand) (string, string) {
	point := 1 + rng.Intn(bits-1)
	c1 := p1[:point] + p2[point:]
	c2 := p2[:point] + p1[point:]
	return fixBinary(c1), fixBinary(c2)
}

func crossoverE(p1, p2 string, rng *rand.Rand) (string, string) {
	point := 1
	if bits > 2 {
		point = 1 + rng.Intn(bits-1)
	}
	c1 := p1[:point] + p2[point:]
	c2 := p2[:point] + p1[point:]
	return fixBinary(c1), fixBinary(c2)
}

var invPhi2 = 0.381966011

func crossoverL(p1, p2 string) (string, string) {

	point := int(float64(bits) * invPhi2)
	if point < 1 {
		point = 1
	}
	if point >= bits {
		point = bits - 1
	}
	c1 := p1[:point] + p2[point:]
	c2 := p2[:point] + p1[point:]
	return fixBinary(c1), fixBinary(c2)
}

func mutationA(ind string, pmut float64, rng *rand.Rand) string {
	if rng.Float64() < pmut {
		pos := rng.Intn(bits)
		b := []byte(ind)
		if b[pos] == '0' {
			b[pos] = '1'
		} else {
			b[pos] = '0'
		}
		return fixBinary(string(b))
	}
	return ind
}

func mutationH(ind string, pmut float64, rng *rand.Rand) string {
	if rng.Float64() < pmut {
		shift := 1 + rng.Intn(bits-1)
		b := []byte(ind)
		rotated := append(b[shift:], b[:shift]...)
		return fixBinary(string(rotated))
	}
	return ind
}

func proportionalSelection(combined []string, n int, rng *rand.Rand) []string {
	fitnesses := make([]float64, len(combined))
	total := 0.0
	for i, ind := range combined {
		fitnesses[i] = fitness(decode(ind))
		if fitnesses[i] < 0 {
			fitnesses[i] = 0
		}
		total += fitnesses[i]
	}
	selected := make([]string, n)
	for i := 0; i < n; i++ {
		r := rng.Float64() * total
		acc := 0.0
		for j, fit := range fitnesses {
			acc += fit
			if r <= acc {
				selected[i] = combined[j]
				break
			}
		}
		if selected[i] == "" {
			selected[i] = combined[len(combined)-1]
		}
	}
	return selected
}

func runEvolution(
	popSize, generations int,
	pcross, pmut float64,
	popStrategy, selType, crossType, mutType int,
	rng *rand.Rand,
) ([]float64, int) {
	var population []string
	if popStrategy == 0 {
		population = createPopulationBlanket(popSize, rng)
	} else {
		population = createPopulationFocus(popSize, rng)
	}

	avgHistory := make([]float64, 0, generations)
	optimumGen := -1
	const targetF = 174.4

	for gen := 0; gen < generations; gen++ {
		var parents []string
		if selType == 0 {
			parents = selectionElite(population)
		} else {
			parents = selectionInbreeding(population, rng)
		}

		offspring := make([]string, 0, len(parents))
		for i := 0; i+1 < len(parents); i += 2 {
			p1, p2 := parents[i], parents[i+1]
			var c1, c2 string
			if rng.Float64() < pcross {
				switch crossType {
				case 0:
					c1, c2 = crossoverA(p1, p2, rng)
				case 1:
					c1, c2 = crossoverE(p1, p2, rng)
				case 2:
					c1, c2 = crossoverL(p1, p2)
				default:
					c1, c2 = crossoverA(p1, p2, rng)
				}
			} else {
				c1, c2 = p1, p2
			}
			offspring = append(offspring, c1, c2)
		}

		for i, ind := range offspring {
			if mutType == 0 {
				offspring[i] = mutationA(ind, pmut, rng)
			} else {
				offspring[i] = mutationH(ind, pmut, rng)
			}
		}

		combined := append([]string{}, population...)
		combined = append(combined, offspring...)
		population = proportionalSelection(combined, popSize, rng)

		sumF := 0.0
		for _, ind := range population {
			sumF += f(decode(ind))
		}
		avgF := sumF / float64(popSize)
		avgHistory = append(avgHistory, avgF)

		if optimumGen == -1 && avgF >= targetF-1e-6 {
			optimumGen = gen
		}
	}
	return avgHistory, optimumGen
}

func saveSeries(path string, hist []float64) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	for i, v := range hist {
		fmt.Fprintf(w, "%d %.6f\n", i, v)
	}
	return w.Flush()
}

func saveOptimum(path string, gen int, val float64) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = fmt.Fprintf(file, "%d %.6f\n", gen, val)
	return err
}

var (
	strategyNames  = []string{"A", "C"}
	selectionNames = []string{"C", "E"}
	crossNames     = []string{"A", "E", "L"}
	mutNames       = []string{"A", "H"}

	strategyTitles = []string{"Strategiya odeyala", "Strategiya fokusirovki"}
	selectionTitle = []string{"Elitnaya selektsiya", "Inbriding"}
	crossTitles    = []string{
		"One-point crossingover",
		"Ordering one-point crossingover",
		"Golden-section crossingover",
	}
	mutTitles = []string{"Simple mutation", "Translocation"}
)

func runAndSave(popSize, generations int, pcross, pmut float64, suffix string, rng *rand.Rand) {
	base := fmt.Sprintf("pop%d_gen%d_pc%d_pm%d%s",
		popSize, generations, int(pcross*100), int(pmut*100), suffix)

	for ps := 0; ps < len(strategyNames); ps++ {
		for sel := 0; sel < len(selectionNames); sel++ {
			groupTag := strategyNames[ps] + "_" + selectionNames[sel]
			groupTitle := strategyTitles[ps] + " + " + selectionTitle[sel]

			combos := len(crossNames) * len(mutNames) // 6
			histories := make([][]float64, combos)
			optimumGens := make([]int, combos)
			comboTitles := make([]string, combos)

			for c := 0; c < len(crossNames); c++ {
				for m := 0; m < len(mutNames); m++ {
					idx := c*len(mutNames) + m
					hist, og := runEvolution(popSize, generations, pcross, pmut,
						ps, sel, c, m, rng)
					histories[idx] = hist
					optimumGens[idx] = og
					comboTitles[idx] = crossTitles[c] + " + " + mutTitles[m]

					dataFile := fmt.Sprintf("%s_%s_%d.dat", base, groupTag, idx)
					if err := saveSeries(dataFile, hist); err != nil {
						fmt.Println("ошибка записи:", err)
					}
					if og != -1 {
						optFile := fmt.Sprintf("%s_%s_%d_opt.dat", base, groupTag, idx)
						_ = saveOptimum(optFile, og, 174.4)
					}
				}
			}

			plotFile := fmt.Sprintf("%s_plot_%s.gp", base, groupTag)
			graph := fmt.Sprintf("%s_graph_%s.png", base, groupTag)

			var sb strings.Builder
			sb.WriteString("set terminal pngcairo size 1400,1600 enhanced font 'Sans,11'\n")
			fmt.Fprintf(&sb, "set output '%s'\n", graph)
			fmt.Fprintf(&sb, "set multiplot layout 3,2 title '%s'\n", groupTitle)
			sb.WriteString("set xlabel 'Generation'\n")
			sb.WriteString("set ylabel 'Average f(x)'\n")
			fmt.Fprintf(&sb, "set xrange [0:%d]\n", generations-1)
			sb.WriteString("set yrange [40:200]\n")
			sb.WriteString("set grid\n")

			for idx := 0; idx < combos; idx++ {
				fmt.Fprintf(&sb, "set title '%s'\n", comboTitles[idx])
				dataFile := fmt.Sprintf("%s_%s_%d.dat", base, groupTag, idx)
				fmt.Fprintf(&sb,
					"plot '%s' using 1:2 with linespoints lc rgb 'blue' pt 7 ps 0.6 notitle",
					dataFile)
				if optimumGens[idx] != -1 {
					optFile := fmt.Sprintf("%s_%s_%d_opt.dat", base, groupTag, idx)
					fmt.Fprintf(&sb,
						", '%s' using 1:2 with points pt 7 ps 2 lc rgb 'red' title 'Optimum'",
						optFile)
				}
				sb.WriteString("\n")
			}
			sb.WriteString("unset multiplot\n")

			if err := os.WriteFile(plotFile, []byte(sb.String()), 0o644); err != nil {
				fmt.Println("ошибка записи скрипта:", err)
				continue
			}

			cmd := exec.Command("gnuplot", plotFile)
			if out, err := cmd.CombinedOutput(); err != nil {
				fmt.Printf("gnuplot %s: %v\n%s\n", plotFile, err, out)
				continue
			}
			fmt.Println("График сохранён:", graph)
		}
	}
}

func readLine(reader *bufio.Reader) string {
	s, _ := reader.ReadString('\n')
	return strings.TrimSpace(s)
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Запуск с параметрами по умолчанию: размер популяции = 10," +
		" число поколений = 50, вероятность кроссинговера = 0.7," +
		" вероятность мутации = 0.2")
	runAndSave(10, 50, 0.7, 0.2, "_default", rng)

	fmt.Print("\nХотите ввести свои параметры? (y/n): ")
	choice := readLine(reader)
	if !strings.EqualFold(choice, "y") {
		fmt.Println("Работа программы завершена.")
		return
	}

	fmt.Print("Введите размер популяции: ")
	popSize, _ := strconv.Atoi(readLine(reader))
	if popSize%2 != 0 {
		popSize++
	}

	fmt.Print("Введите число поколений (минимум 50): ")
	generations, _ := strconv.Atoi(readLine(reader))
	if generations < 50 {
		generations = 50
	}

	fmt.Print("Введите вероятность кроссинговера (0-1): ")
	pcross, _ := strconv.ParseFloat(readLine(reader), 64)

	fmt.Print("Введите вероятность мутации (0-1): ")
	pmut, _ := strconv.ParseFloat(readLine(reader), 64)

	fmt.Printf("\nЗапуск с пользовательскими параметрами: размер популяции = %d,"+
		" число поколений = %d, вероятность кроссинговера = %.2f,"+
		" вероятность мутации = %.2f\n", popSize, generations, pcross, pmut)
	runAndSave(popSize, generations, pcross, pmut, "_user", rng)
}
