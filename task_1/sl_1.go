package task1

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type kv struct {
	Key   int
	Value int
}

// Successfully completed
func TaskOneSolver() {
	fmt.Println("Task 1")
	fmt.Println("=============================")

	f, err := os.Open("./task_1/input.txt")
	if err != nil {
		fmt.Printf("Can't open file: %v\n", err)
	}
	defer f.Close()

	counterMap := make(map[int]int, 0)

	s := bufio.NewScanner(f)
	for s.Scan() {
		num, err := strconv.Atoi(s.Text())
		if err != nil {
			fmt.Printf("Can't convert line to int: %v\n", err)
		}
		counterMap[num]++
	}

	var ss []kv
	for k, v := range counterMap {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	mostCommonResult := 0
	leastCommonResult := 0

	// Three most common things in the list
	for _, kv := range ss[:3] {
		if mostCommonResult == 0 {
			mostCommonResult += kv.Key
		} else {
			mostCommonResult *= kv.Key
		}
		fmt.Printf("Key: %d, Value: %d\n", kv.Key, kv.Value)
	}

	for _, kv := range ss[len(ss)-3:] {
		if leastCommonResult == 0 {
			leastCommonResult += kv.Key
		} else {
			leastCommonResult *= kv.Key
		}
	}

	fmt.Printf("Most common res: %v\n", mostCommonResult)
	fmt.Printf("Least common res: %v\n", leastCommonResult)
	fmt.Println("=============================")
}
