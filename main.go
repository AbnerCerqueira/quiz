package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func main() {
	csvFilename := flag.String("csv", "problems.csv", "path para arquivo csv no formato 'question, answer'")
	timeLimit := flag.Int("limit", 30, "tempo limite para o quiz em segundos")
	shuffleQuiz := flag.Bool("shuffle", true, "escolher se as perguntas do quiz sejam apresentadas de forma aleatória quando rodar o programa")
	flag.Parse()

	file, err := os.Open(*csvFilename)
	if err != nil {
		exit(fmt.Sprintf("Erro ao abrir arquivo CSV: %s\n", *csvFilename))
	}
	defer file.Close()

	r := csv.NewReader(file)
	lines, err := r.ReadAll()
	if err != nil {
		exit("Erro ao ler arquivo CSV")
	}

	problems := parseLines(lines)

	if *shuffleQuiz {
		shuffleProblems(problems)
	}

	timer := time.NewTimer(time.Duration(*timeLimit) * time.Second)
	correct := 0

problemLoop:
	for i, p := range problems {
		fmt.Printf("Problema #%d: %s = ", i+1, p.q)

		answerCh := make(chan string)
		go func() {
			var answer string
			fmt.Scanf("%s\n", &answer)
			answerCh <- answer
		}()

		select {
		case <-timer.C:
			fmt.Println()
			break problemLoop
		case answer := <-answerCh:
			if answer == p.a {
				correct++
			}
		}
	}

	fmt.Printf("Você acertou %d de %d\n", correct, len(problems))
}

func parseLines(lines [][]string) []problem {
	problems := make([]problem, len(lines))

	for i, l := range lines {
		problems[i] = problem{
			q: strings.TrimSpace(l[0]),
			a: strings.TrimSpace(l[1]),
		}
	}

	return problems
}

func shuffleProblems(problems []problem) {
	rand.Shuffle(len(problems), func(i, j int) {
		problems[i], problems[j] = problems[j], problems[i]
	})
}

type problem struct {
	q string
	a string
}

func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
