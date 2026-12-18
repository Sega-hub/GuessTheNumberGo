package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

type gameData struct {
	GameDate     time.Time
	GameResult   string
	GameAttempts int
}

func enterInteger(scanner *bufio.Scanner, prompt string) int {

	for {

		fmt.Printf("\n %s", prompt)

		// получаем ввод пользователя строкой типа string и сразу проверяем
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				log.Fatalf("Ошибка чтения: %v", err) // это условие как раз проверяет реальную ошибку, какой то сбой
			}
			log.Fatal("Ввод прерван пользователем (EOF)") // а тут обрабатываем ctrl + z и аналогично на других ОС, чтоб не уйти в while
		}

		input := strings.TrimSpace(scanner.Text()) // используем библиотеку strings, чтоб обрезать пустоту у строки

		num, err := strconv.Atoi(input) // конвертируем string в int с помощью библиотеки strconv

		if err != nil {
			fmt.Println("Вы ввели неверное значение, можно вводить только числа!")
			continue
		}

		return num
	}
}

func getRandom(end int) int {
	return rand.IntN(end) + 1 //сдвигаем шаг, чтоб случайно число было в диапазоне от 1 до 100, а не от 0 до 99
}

func showHint(num, rnd int) string {

	dif := num - rnd

	if dif < 0 {
		dif *= -1
	}

	switch {
	case dif <= 5:
		return "Подсказка: ГОРЯЧО"
	case dif <= 15:
		return "Подсказка: ТЕПЛО"
	default:
		return "Подсказка: ХОЛОДНО"
	}
}

func gameLvl(scanner *bufio.Scanner) (int, int) {

	fmt.Println("Привет, для началы игры Угадай число - выбери уровень сложности\nВведи нужную цифру для выбора\n1 - Легко\n2 - Средне\n3 - Сложно")

	for {

		num := enterInteger(scanner, "Введите число обозначающее уровень сложности: ")

		switch num {
		case 1:
			return 15, 50
		case 2:
			return 10, 100
		case 3:
			return 5, 200
		default:
			fmt.Println("Такого уровня нет. Введите 1, 2 или 3.")
		}

	}

}

func gameLogic(attempts, rnd int, scanner *bufio.Scanner) {

	memory := make([]int, 0, attempts) //память последних

	for i := 0; i < attempts; i++ {

		num := enterInteger(scanner, "Введите число: ") // для ввода числа пользователем
		memory = append(memory, num)

		if num != rnd {
			if i == attempts-1 {
				color.Red("Неугадал и попытки кончились, загаданное число %d \n", rnd)
				color.Red("Ваши ответы %v\n", memory)
				gd := gameData{time.Now(), "Проигрышь", i + 1}
				saveData(gd)
			} else {

				fmt.Println(showHint(num, rnd)) // подсказка горячо/холодно

				if num > rnd {
					color.Yellow("Секретное число меньше👇. Попытка %d из %d \n", i+1, attempts)
					color.Magenta("Введенные числа: %v", memory)
				} else {
					color.Yellow("Секретное число больше👆. Попытка %d из %d \n", i+1, attempts)
					color.Magenta("Введенные числа: %v", memory)
				}
			}

		} else {
			color.Green("Вау, угадал - поздравляю! Попытка %d из %d \n", i+1, attempts)
			color.Green("Ваши ответы %v\n", memory)
			gd := gameData{time.Now(), "Победа", i + 1}
			saveData(gd)
			break
		}
	}

}

func saveData(data gameData) {

	dataArray := make([]gameData, 0)

	//читаем текущий файл
	fileData, err := os.ReadFile("results.json")

	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("Файл не существует, создаём новый")
		} else {
			fmt.Printf("Ошибка чтения файла: %v\n", err)
			return
		}
	} else {
		//записываем в массив то что было в файле
		err = json.Unmarshal(fileData, &dataArray)

		if err != nil {
			fmt.Printf("Ошибка раскодировки %v", err)
			return
		}
	}

	//добавляем новые игры
	dataArray = append(dataArray, data)

	//переобразовываем весь слайс в json
	jsonData, err := json.Marshal(dataArray)

	if err != nil {
		fmt.Printf("Ошибки преобразования %v", err)
		return
	}

	//сохраняем историю игр
	err = os.WriteFile("results.json", jsonData, 0644)

	if err != nil {
		fmt.Printf("Ошибка записи в файл %v", err)
		return
	}

}

func main() {

	//создаём сканер для считывания ввода
	scanner := bufio.NewScanner(os.Stdin)

	//получаем сложность
	attempts, end := gameLvl(scanner)

	rnd := getRandom(end) // получаем случайное число

	gameLogic(attempts, rnd, scanner) // основная логика игры

	for {

		fmt.Println("Игра завершена, попробуем ещё раз?\n 1 - да \n 2 - нет")
		answ := enterInteger(scanner, "Введите число обозначающее ответ: ")

		switch answ {
		case 1:
			attempts, end := gameLvl(scanner)
			rnd := getRandom(end)
			gameLogic(attempts, rnd, scanner) // начать зановао
		case 2:
			fmt.Println("Принято, до новых встреч!")
			return
		default:
			fmt.Println("Такого уровня нет. Введите 1 или 2.")
		}

	}

}
