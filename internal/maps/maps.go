package maps

import (
	"math"
	"sort"
)

type User struct {
	ID     int
	Name   string
	City   string
	Active bool
	Tags   []string
}

type Product struct {
	SKU      string
	Quantity int
	Price    int
}

func CountWords(words []string) map[string]int {
	result := make(map[string]int)
	for _, word := range words {
		result[word]++
	}
	return result
}

// TODO: посчитать, сколько раз встречается каждое слово.
// Вернуть новую готовую к записи map. Регистр и пустая строка имеют значение.

func GetOrDefault(values map[string]int, key string, fallback int) int {
	value, ok := values[key]
	if ok == false {
		return fallback
	}
	return value
}

// TODO: вернуть значение существующего ключа или fallback, если ключ отсутствует.
// Нулевое значение по существующему ключу должно возвращаться как обычное значение.

func DeleteAndReport(values map[string]int, key string) bool {
	_, ok := values[key]
	if ok == false {
		return false
	}
	delete(values, key)
	return true
}

// TODO: удалить ключ и сообщить, существовал ли он до вызова.
// Для отсутствующего ключа, пустой и nil map вернуть false без panic.

func MergeCounters(left, right map[string]int) map[string]int {
	lefs := make(map[string]int, len(left)+len(right))
	for k, v := range left {
		lefs[k] = v
	}
	for k, v := range right {
		lefs[k] += v
	}
	return lefs
}

// TODO: объединить два счётчика в новой map, складывая значения общих ключей.
// Исходные map после вызова должны остаться без изменений.

func KeysByValueAtLeast(values map[string]int, min int) []string {
	value := make([]string, 0, len(values))
	for k := range values {
		if values[k] >= min {
			value = append(value, k)
		}
	}
	sort.Strings(value)
	return value
}

// TODO: вернуть ключи, значения которых не меньше min.
// Результат должен иметь стабильный алфавитный порядок.

func MaxKeyByValue(values map[string]int) (string, bool) {
	if len(values) == 0 {
		return "", false
	}
	valueMax := math.MinInt32
	keyMax := ""
	for k, v := range values {
		if v > valueMax {
			valueMax = v
			keyMax = k
		}
		if v == valueMax {
			valueMax = v
			if k < keyMax {
				keyMax = k
			}
		}
	}
	return keyMax, true
}

// TODO: найти ключ с максимальным значением.
// Для пустого входа вернуть "", false; при равенстве выбрать меньший ключ по алфавиту.

func BuildUserIndex(users []User) map[int]User {
	result := make(map[int]User, len(users))
	for _, user := range users {
		result[user.ID] = user
	}
	return result
}

// TODO: построить индекс пользователей по ID.
// Если один ID встречается несколько раз, в результате должен остаться последний пользователь.

func GroupActiveUsersByCity(users []User) map[string][]User {
	result := make(map[string][]User, len(users))
	for _, user := range users {
		if user.Active == true {
			result[user.City] = append(result[user.City], user)
		}
	}
	return result
}

// TODO: сгруппировать только активных пользователей по городу.
// Порядок пользователей внутри каждого города должен совпадать с исходным слайсом.

func CountTags(users []User) map[string]int {
	result := make(map[string]int)
	for _, user := range users {
		for _, tag := range user.Tags {
			result[tag]++
		}
	}
	return result
}

// TODO: посчитать все появления тегов у всех пользователей.
// Повторяющийся тег у одного пользователя также считается отдельным появлением.

func BuildInventory(products []Product) map[string]Product {
	result := make(map[string]Product, len(products))
	for _, product := range products {
		result[product.SKU] = product
	}
	return result
}

// TODO: построить склад по SKU.
// При повторном SKU оставить последнюю запись из входного слайса.

func ReserveStock(inventory map[string]Product, sku string, count int) bool {
	product, ok := inventory[sku]
	if ok == false || count <= 0 {
		return false
	}
	if product.Quantity < count {
		return false
	}
	product.Quantity -= count
	inventory[sku] = product
	return true
}

// TODO: уменьшить остаток существующего товара на положительное count, если товара хватает.
// При неуспехе вернуть false и не менять склад.

func Restock(inventory map[string]*Product, sku string, count int) bool {
	product, ok := inventory[sku]
	if ok == false || count <= 0 || product == nil {
		return false
	}
	inventory[sku].Quantity += count
	return true
}

// TODO: увеличить остаток товара, хранящегося в map как указатель.
// Ключ должен существовать, указатель не должен быть nil, count должен быть положительным.

func LowStockSKUs(inventory map[string]Product, limit int) []string {
	result := make([]string, 0, len(inventory))
	for key, value := range inventory {
		if value.Quantity <= limit {
			result = append(result, key)
		}
	}
	sort.Strings(result)
	return result
}

// TODO: вернуть SKU товаров с остатком не больше limit.
// Результат должен иметь стабильный алфавитный порядок.

func InventoryValue(inventory map[string]Product) int {
	result := 0
	for _, product := range inventory {
		result += product.Quantity * product.Price
	}
	return result
}

// TODO: посчитать общую стоимость склада как сумму Quantity * Price.
// Пустой и nil склад имеют стоимость 0.

func ApplyPriceUpdates(inventory map[string]Product, updates map[string]int) int {
	count := 0
	for key, value := range updates {
		product, ok := inventory[key]
		if ok == false || value <= 0 {
			continue
		}
		product.Price = value
		inventory[key] = product
		count++
	}
	return count
}

// TODO: применить положительные новые цены только к существующим товарам.
// Вернуть число реально обновлённых товаров; неизвестные SKU и неположительные цены пропустить.
