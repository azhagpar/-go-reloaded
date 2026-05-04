package main

import (
	"bufio"
	"fmt"
	"os"

	"azhagpar/go-mod/processor"
)

// main обрабатывает аргументы командной строки, читает входной файл, применяет преобразования и записывает результат.
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// run выполняет основную логику программы.
func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("usage: go run main.go <input_txt> <output_txt>")
	}

	inputPath, outputPath := os.Args[1], os.Args[2]
	// fmt.Println(outputPath)

	if !(outputPath == "result.txt") {
		fmt.Println("Error: output file must be only result.txt")
		os.Exit(1)
	}

	// Открываем входной файл
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("cannot open input file: %v", err)
	}
	defer inputFile.Close()

	// Создаем выходной файл
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("cannot create output file: %v", err)
	}
	defer outputFile.Close()

	// Настраиваем сканнер и писатель
	scanner := bufio.NewScanner(inputFile)
	// Устанавливаем буфер до 1MB для больших строк
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	writer := bufio.NewWriter(outputFile)

	// Обрабатываем строки
	for scanner.Scan() {
		// Получаем текущую строку из файла
		line := scanner.Text()
		result := processor.TheProcessor(line)

		// Пытаемся записать обработанную строку в выходной файл
		if _, err := writer.WriteString(result + "\n"); err != nil {
			return fmt.Errorf("cannot write to output file: %v", err)
		}
	}

	// Проверяем ошибки чтения
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("cannot read input file: %v", err)
	}

	// Сбрасываем буфер
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("cannot flush output buffer: %v", err)
	}

	fmt.Printf("Output written to %s\n", outputPath)
	return nil
}
