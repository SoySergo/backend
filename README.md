# Project

Проект на Go с использованием Fiber, PostgreSQL, Zap Logger и Prometheus/Grafana для мониторинга.

## Используемые технологии

- **Go** - язык программирования
- **Fiber** - HTTP фреймворк
- **PostgreSQL (pgx)** - драйвер для работы с PostgreSQL
- **Zap** - логгер
- **Viper** - конфигурация приложения
- **Prometheus & Grafana** - мониторинг и визуализация метрик
- **Docker & Docker Compose** - контейнеризация


## Мониторинг

- **Prometheus**: доступен по адресу http://localhost:9090
- **Grafana**: доступен по адресу http://localhost:3000 (логин: admin, пароль: admin)
- **Метрики API**: доступны по адресу http://localhost:8080/metrics

## Логирование

Логи обрабатываются с помощью Zap Logger и включают следующую информацию:
- Метка модуля/компонента
- Уровень логирования (debug, info, warn, error)
- Сообщение
- Контекстные данные (ID пользователя, информация о запросе и т.д.)

## Обработка ошибок

В приложении используется кастомная система обработки ошибок, которая включает:
- Типы ошибок (внутренние, базы данных, валидации и т.д.)
- Информацию о месте возникновения ошибки (файл, функция, строка)
- Детальное логирование ошибок

## Метрики

Приложение собирает следующие метрики:
- Общее количество HTTP запросов
- Длительность HTTP запросов
- Количество запросов к базе данных
- Длительность запросов к базе данных
- Количество активных соединений с базой данных
- Количество ошибок по типам

## Миграции

- Генерация файла миграций:
    migrate create -ext sql -dir ./internal/database/migrations <name>
- Запустить миграции: docker-compose up migrations
- Узнать версию (Локально): migrate -database "postgres://name:password@localhost:5433/rent_db?sslmode=disable" -path ../internal/database/migrations version

- Откатить миграцию: migrate -database "postgres://<name>:<pass>@localhost:5433/rent_db?sslmode=disable" -path ./internal/database/migrations force 20250525111851

## Установить расширения postgres

- CREATE EXTENSION postgis;



## Переводчик

**Пример 1: Перевод одного текста на конкретный язык**
	fmt.Println("=== Перевод одного текста на русский ===")
	result, err := translator.Translate(ctx, "Hello world!", "ru")
	if err != nil {
		log.Fatalf("Translation failed: %v", err)
	}
	fmt.Printf("Original: Hello world!\nTranslated (%s): %s\n", result.TargetLang, result.Text)

**Пример 2: Перевод массива текстов на конкретный язык**
	fmt.Println("\n=== Перевод массива текстов на немецкий ===")
	texts := []string{
		"Hello, how are you?",
		"I hope you're doing well",
		"This is a test message",
	}
	
	multiResult, err := translator.TranslateTexts(ctx, texts, "de")
	if err != nil {
		log.Fatalf("Batch translation failed: %v", err)
	}
	
	for i, res := range multiResult.Results {
		fmt.Printf("Original: %s\nTranslated (%s): %s\n\n", texts[i], res.TargetLang, res.Text)
	}

**Пример 3: Перевод одного текста на все языки**
	fmt.Println("=== Перевод одного текста на все языки ===")
	allLangResults, err := translator.TranslateToAllLanguages(ctx, "This library supports translation to multiple languages")
	if err != nil {
		log.Printf("Warning: some translations failed: %v", err)
	}
	
	for lang, res := range allLangResults {
		fmt.Printf("Language: %s, Translation: %s\n", lang, res.Text)
	}

**Пример 4: Перевод массива текстов на все языки**
	// Это может занять некоторое время из-за ограничений на количество запросов
	fmt.Println("\n=== Перевод массива текстов на все языки ===")
	start := time.Now()
	
	batchTexts := []string{
		"First sentence to translate",
		"Second sentence to translate",
		"Third sentence with some more words",
	}
	
	allLangBatchResults, err := translator.TranslateTextsToAllLanguages(ctx, batchTexts)
	if err != nil {
		log.Printf("Warning: some batch translations failed: %v", err)
	}
	
	fmt.Printf("Translation to all languages completed in %v\n", time.Since(start))
	
	// Выводим результат для одного языка в качестве примера
	if ruResults, ok := allLangBatchResults["ru"]; ok {
		fmt.Println("\nПример результата для русского языка:")
		for i, res := range ruResults.Results {
			fmt.Printf("Original: %s\nTranslated: %s\n\n", batchTexts[i], res.Text)
		}
	}

**Пример 5: Демонстрация работы с большим массивом текстов (автоматическое разбиение на чанки)**
	fmt.Println("=== Демонстрация работы с большим массивом текстов ===")
	var largeTexts []string
	for i := 0; i < 120; i++ {
		largeTexts = append(largeTexts, fmt.Sprintf("Text item number %d for translation", i))
	}
	
	fmt.Printf("Translating %d texts to Spanish (will be automatically split into chunks)...\n", len(largeTexts))
	start = time.Now()
	
	largeResults, err := translator.TranslateTexts(ctx, largeTexts, "es")
	if err != nil {
		log.Fatalf("Large batch translation failed: %v", err)
	}
	
	fmt.Printf("Translation of %d texts completed in %v\n", len(largeTexts), time.Since(start))
	fmt.Printf("Got %d results back\n", len(largeResults.Results))
	
	// Показываем первые 3 результата
	for i := 0; i < 3 && i < len(largeResults.Results); i++ {
		fmt.Printf("Sample %d: %s\n", i+1, largeResults.Results[i].Text)
	}
