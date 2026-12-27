package main

import (
	"fmt"
	"os"
	"strings"
)

type scenarioInfo struct {
	id          string
	summary     string
	semantics   string
	parameters  string
	constraints string
	limitations string
}

var supportedScenarios = []scenarioInfo{
	{
		id:          "duplicate",
		summary:     "Проверка повторной доставки одного события.",
		semantics:   "Одно логическое событие доставляется целевой системе несколько раз.",
		parameters:  "repetitions — количество доставок.",
		constraints: "Ровно одно событие и одна цель; repetitions не превышает max_deliveries.",
		limitations: "Проверяет поведение при повторной доставке, но не моделирует произвольные сбои сети.",
	},
	{
		id:          "out-of-order",
		summary:     "Проверка обработки событий с нарушенным порядком.",
		semantics:   "Несколько событий доставляются в заданной последовательности, отличающейся от исходной.",
		parameters:  "delivery_order — перестановка идентификаторов событий.",
		constraints: "Не менее двух событий, ровно одна цель; каждый идентификатор используется ровно один раз.",
		limitations: "Проверяет одну заданную перестановку за сценарий.",
	},
	{
		id:          "ambiguous-ack",
		summary:     "Проверка потери подтверждения после выполнения операции.",
		semantics:   "Результат первой доставки считается неизвестным; затем выполняется повторная доставка.",
		parameters:  "Параметры не предусмотрены.",
		constraints: "Ровно одно событие и одна цель; max_deliveries не меньше двух.",
		limitations: "Моделирует неопределённость результата доставки, а не произвольное поведение транспортной сети.",
	},
	{
		id:          "concurrent",
		summary:     "Проверка параллельной обработки событий.",
		semantics:   "Несколько событий обрабатываются с контролируемым требованием к перекрытию попыток.",
		parameters:  "min_overlap_attempts — минимальное число перекрывающихся попыток; min_overlap_duration — минимальная длительность перекрытия.",
		constraints: "Не менее двух событий и одна цель; число попыток перекрытия не превышает число событий.",
		limitations: "Фактическое перекрытие зависит от поведения целевой системы и ограничений времени выполнения.",
	},
}

func runList(args []string) int {
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, "usage: erk list")
		return 4
	}

	for _, scenario := range supportedScenarios {
		fmt.Printf("%-14s %s\n", scenario.id, scenario.summary)
	}
	return 0
}

func runDescribe(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: erk describe SCENARIO")
		return 4
	}

	for _, scenario := range supportedScenarios {
		if scenario.id != args[0] {
			continue
		}

		fmt.Printf("Scenario: %s\n\n", scenario.id)
		fmt.Printf("Semantics:\n%s\n\n", scenario.semantics)
		fmt.Printf("Parameters:\n%s\n\n", scenario.parameters)
		fmt.Printf("Constraints:\n%s\n\n", scenario.constraints)
		fmt.Printf("Limitations:\n%s\n", scenario.limitations)
		return 0
	}

	fmt.Fprintf(os.Stderr, "unknown scenario: %s\n", strings.TrimSpace(args[0]))
	return 4
}
