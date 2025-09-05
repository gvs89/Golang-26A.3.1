package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Кольцевой буфер
type RingBuffer struct {
	data []int
	head int
	tail int
	size int
	lock sync.Mutex
}

func NewRingBuffer(size int) *RingBuffer {
	return &RingBuffer{
		data: make([]int, size),
		size: size,
	}
}

func (rb *RingBuffer) Add(value int) {
	rb.lock.Lock()
	defer rb.lock.Unlock()

	rb.data[rb.tail] = value
	rb.tail = (rb.tail + 1) % rb.size
	log.Printf("[buffer] add=%d tail=%d", value, rb.tail)
}

func (rb *RingBuffer) GetAll() []int {
	rb.lock.Lock()
	defer rb.lock.Unlock()

	result := make([]int, 0, rb.size)
	for i := rb.head; i != rb.tail; i = (i + 1) % rb.size {
		result = append(result, rb.data[i])
	}
	log.Printf("[buffer] get_all size=%d", len(result))

	// Сброс указателей
	rb.head = rb.tail
	return result
}

// --- Стадии пайплайна ---

func negativeFilter(numbers []int) []int {
	filtered := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if n >= 0 {
			filtered = append(filtered, n)
		}
	}
	log.Printf("[stage:negativeFilter] in=%v out=%v", numbers, filtered)
	return filtered
}

func mod3Filter(numbers []int) []int {
	filtered := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if n%3 == 0 && n != 0 {
			filtered = append(filtered, n)
		}
	}
	log.Printf("[stage:mod3Filter] in=%v out=%v", numbers, filtered)
	return filtered
}

// --- Основная логика пайплайна ---

func consoleSource(buffer *RingBuffer) {
	log.Println("[source] start reading from stdin (type 'exit' to stop)")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		log.Printf("[source] line=%q", line)

		if line == "" || line == "exit" {
			log.Println("[source] stop signal received")
			break
		}

		fields := strings.Fields(line)
		numbers := make([]int, 0, len(fields))
		for _, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				log.Printf("[source] skip non-int token=%q err=%v", field, err)
				continue
			}
			numbers = append(numbers, n)
		}
		log.Printf("[source] parsed=%v", numbers)

		// Этапы
		positiveNumbers := negativeFilter(numbers)
		mod3Numbers := mod3Filter(positiveNumbers)

		for _, n := range mod3Numbers {
			buffer.Add(n)
		}
	}
	if err := scanner.Err(); err != nil {
		log.Printf("[source] error: %v", err)
	}
	log.Println("[source] finished")
}

func bufferConsumer(buffer *RingBuffer, interval time.Duration) {
	log.Printf("[consumer] start interval=%s", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("[consumer] tick")
			data := buffer.GetAll()
			if len(data) > 0 {
				log.Printf("[consumer] flush count=%d data=%v", len(data), data)
				fmt.Printf("Получены данные: %v\n", data)
			} else {
				log.Println("[consumer] nothing to flush")
			}
		}
	}
}

func main() {
	// Пишем логи в stdout (по умолчанию log пишет в stderr)
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	const bufferSize = 10
	const flushInterval = 2 * time.Second

	log.Printf("[main] start bufferSize=%d flushInterval=%s", bufferSize, flushInterval)

	buffer := NewRingBuffer(bufferSize)

	go consoleSource(buffer)
	go bufferConsumer(buffer, flushInterval)

	fmt.Println("Вводите числа через пробел. Для выхода введите 'exit'.")
	log.Println("[main] running…")
	select {}
}