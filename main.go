package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/bikesharing"
)

func main() {
	fmt.Println("=== ЛАБОРАТОРНА РОБОТА №2 ===")
	fmt.Println("Варіант 12: Міський велопрокат")
	fmt.Println("Показник: Доступні велосипеди на станції")
	fmt.Println("Одиниця вимірювання: шт.")
	fmt.Println("Допустимий діапазон: 0–80 шт.")
	fmt.Println("Категорії: немає (0), мало (1–5), достатньо (6–25), багато (>25)\n")

	reader := bufio.NewReader(os.Stdin)

	// 1. Введення та перевірка кількості станцій (5-100)
	var count int
	for {
		fmt.Print("Введіть кількість станцій (від 5 до 100): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Помилка читання. Спробуйте ще раз.")
			continue
		}
		input = strings.TrimSpace(input)
		val, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Помилка: потрібно ввести ціле число!")
			continue
		}
		if val < 5 || val > 100 {
			fmt.Println("Помилка: число має бути від 5 до 100!")
			continue
		}
		count = val
		break
	}

	// 2. Введення та перевірка назви міста
	var city string
	for {
		fmt.Print("Введіть назву міста (наприклад, Vinnytsia): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Помилка читання.")
			continue
		}
		city = strings.TrimSpace(input)
		if city == "" {
			fmt.Println("Помилка: назва міста не може бути порожньою!")
			continue
		}
		break
	}

	// 3. Отримання даних від генератора
	fmt.Printf("\nОтримання даних для міста %s (%d станцій)...\n", city, count)
	values, err := bikesharing.Generate(count, city)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	// 4. Перевірка кількості та предметного діапазону (0-80)
	if len(values) != count {
		fmt.Printf("Помилка: очікували %d елементів, отримали %d\n", count, len(values))
		return
	}
	for i, v := range values {
		if v < 0 || v > 80 {
			fmt.Printf("Помилка: елемент [%d] = %d виходить за межі діапазону 0–80 шт.\n", i, v)
			return
		}
	}

	// 5. Виведення повного зрізу з одиницею вимірювання
	fmt.Printf("\nОтримані дані для міста %s:\n", city)
	for i, v := range values {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d шт.", v)
	}
	fmt.Println()

	// 6. Статистика (Сума, Мінімум, Максимум, Середнє)
	sum := 0
	minVal := values[0]
	maxVal := values[0]

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	avgVal := float64(sum) / float64(count)

	fmt.Println("\n--- СТАТИСТИКА ---")
	fmt.Printf("Кількість станцій: %d\n", count)
	fmt.Printf("Всього велосипедів: %d шт.\n", sum)
	fmt.Printf("Мінімум:           %d шт.\n", minVal)
	fmt.Printf("Максимум:          %d шт.\n", maxVal)
	fmt.Printf("Середнє:           %.2f шт.\n", avgVal)

	// 7. Категорії та їх підрахунок через map
	categories := map[string]int{
		"немає (0)":        0,
		"мало (1-5)":       0,
		"достатньо (6-25)": 0,
		"багато (>25)":     0,
	}

	for _, v := range values {
		switch {
		case v == 0:
			categories["немає (0)"]++
		case v >= 1 && v <= 5:
			categories["мало (1-5)"]++
		case v >= 6 && v <= 25:
			categories["достатньо (6-25)"]++
		default:
			categories["багато (>25)"]++
		}
	}

	fmt.Println("\n--- РОЗПОДІЛ ЗА КАТЕГОРІЯМИ ---")
	catOrder := []string{"немає (0)", "мало (1-5)", "достатньо (6-25)", "багато (>25)"}
	for _, cat := range catOrder {
		fmt.Printf("%-18s: %d станцій\n", cat, categories[cat])
	}

	if categories["немає (0)"] > 0 {
		fmt.Printf("УВАГА: %d станцій зовсім без велосипедів!\n", categories["немає (0)"])
	}

	// 8. Пошук повторів Способом 1 (Попарне порівняння O(n^2))
	fmt.Println("\n--- ПОШУК ПОВТОРІВ (Спосіб 1: O(n^2)) ---")
	type dup struct {
		val   int
		count int
	}
	var pairsRes []dup
	visited := make([]bool, len(values))

	for i := 0; i < len(values); i++ {
		if visited[i] {
			continue
		}
		c := 1
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				c++
				visited[j] = true
			}
		}
		if c > 1 {
			pairsRes = append(pairsRes, dup{val: values[i], count: c})
		}
	}

	if len(pairsRes) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		for _, d := range pairsRes {
			fmt.Printf("Значення %d шт. зустрічається %d разів\n", d.val, d.count)
		}
	}

	// 9. Пошук повторів Способом 2 (Частотний map O(n))
	fmt.Println("\n--- ПОШУК ПОВТОРІВ (Спосіб 2: O(n)) ---")
	freq := make(map[int]int)
	for _, v := range values {
		freq[v]++
	}

	var mapRes []dup
	seen := make(map[int]bool)
	for _, v := range values {
		if freq[v] > 1 && !seen[v] {
			mapRes = append(mapRes, dup{val: v, count: freq[v]})
			seen[v] = true
		}
	}

	if len(mapRes) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		for _, d := range mapRes {
			fmt.Printf("Значення %d шт. зустрічається %d разів\n", d.val, d.count)
		}
	}

	// 10. Повна перевірка збігу двох способів (значення та частоти)
	isEqual := len(pairsRes) == len(mapRes)
	if isEqual {
		for i := range pairsRes {
			if pairsRes[i] != mapRes[i] {
				isEqual = false
				break
			}
		}
	}

	if isEqual {
		fmt.Println("\n[ОК] Обидва алгоритми пошуку повторів дали ідентичний результат!")
	} else {
		fmt.Println("\n[ПОМИЛКА] Результати алгоритмів не збігаються!")
	}
}
