package main

import (
	"bufio"
	"fmt"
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

// Создание нового кольцевого буфера
func NewRingBuffer(size int) *RingBuffer {
	return &RingBuffer{
		data: make([]int, size),
		size: size,
	}
}

// Добавление элемента в буфер
func (rb *RingBuffer) Add(value int) {
	rb.lock.Lock()
	defer rb.lock.Unlock()

	rb.data[rb.tail] = value
	rb.tail = (rb.tail + 1) % rb.size
}

// Получение всех элементов из буфера
func (rb *RingBuffer) GetAll() []int {
	rb.lock.Lock()
	defer rb.lock.Unlock()

	result := make([]int, 0, rb.size)
	for i := rb.head; i != rb.tail; i = (i + 1) % rb.size {
		result = append(result, rb.data[i])
	}

	// Сбрасываем указатели
	rb.head = rb.tail

	return result
}

// Стадии пайплайна

// Фильтрация отрицательных чисел
func negativeFilter(numbers []int) []int {
	filtered := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if n >= 0 {
			filtered = append(filtered, n)
		}
	}
	return filtered
}

// Фильтрация чисел, не кратных 3
func mod3Filter(numbers []int) []int {
	filtered := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if n%3 == 0 && n != 0 {
			filtered = append(filtered, n)
		}
	}
	return filtered
}

// Основная логика пайплайна

// Источник данных из консоли
func consoleSource(buffer *RingBuffer) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line == "exit" {
			break
		}

		fields := strings.Fields(line)
		numbers := make([]int, 0, len(fields))
		for _, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				continue
			}
			numbers = append(numbers, n)
		}

		// Этап фильтрации отрицательных чисел
		positiveNumbers := negativeFilter(numbers)

		// Этап фильтрации чисел, не кратных 3
		mod3Numbers := mod3Filter(positiveNumbers)

		// Добавление в буфер
		for _, n := range mod3Numbers {
			buffer.Add(n)
		}
	}
}

// Потребитель данных из буфера
func bufferConsumer(buffer *RingBuffer, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			data := buffer.GetAll()
			if len(data) > 0 {
				fmt.Printf("Получены данные: %v\n", data)
			}
		}
	}
}

// Главная функция
func main() {
	const bufferSize = 10   // Размер кольцевого буфера
	const flushInterval = 2 // Интервал опустошения буфера в секундах

	// Создание кольцевого буфера
	buffer := NewRingBuffer(bufferSize)

	// Запуск источника данных из консоли
	go consoleSource(buffer)

	// Запуск потребителя данных из буфера
	go bufferConsumer(buffer, time.Second*flushInterval)

	// Ожидание завершения программы
	fmt.Println("Вводите числа через пробел. Для выхода введите 'exit'.")
	select {}
}
