# Проект "Антиплагиат"

---

## Общая структура и идея архитектуры

Система разделена на 3 микросервиса:

### 1. **FileStorage Service**

* Отвечает за загрузку и отдачу файлов через MinIO (S3)

### 2. **Analysis Service**

* Хранит работы и отчёты о плагиате в Postgres
* Определяет, похожа ли новая работа на ранее поданные
* Генерирует облако слов
  
### 3. **Gateway Service**

* API Gateway для клиентов
* Проксирует запросы между FileStorage и Analysis

---

## User Flow

1. **POST /works** (Gateway): студент отправляет работу (student_id + assignment_id + файл)
2. Gateway сохраняет файл в FileStorage, получает fileID
3. Gateway отправляет (studentID, assignmentID, fileID) в Analysis
4. Analysis сохраняет работу, проводит анализ, выводит is_plagiarized
5. Пользователь может запросить:
    * `GET /assignments/reports` — отчёты по заданию
    * `GET /works/wordcloud?work_id=...` — облако слов

---

## API Gateway

Swagger-документация доступна по адресу: [http://localhost:8082/swagger/index.html](http://localhost:8082/swagger/index.html)

---

## Эндпоинты

### Gateway

* `POST /works` – загрузить работу
* `GET  /assignments/reports?assignment_id=...` – получить отчёты по заданию
* `GET  /works/wordcloud?work_id=...` – сгенерировать облако слов по работе

### FileStorage (внутренние)

* `POST /files` – загрузить файл
* `GET  /files/{file_id}` – получить файл по ID

### Analysis (внутренние)

* `POST /analysis/works` – запуск анализа
* `GET  /assignments/reports?assignment_id=...` – получить отчёты по заданию
* `GET  /works/wordcloud?work_id=...`

---

## Запуск

### Перед запуском:

1. Создать `.env` на основе `.env.example`
2. Установить `swag` и сгенерируйте Swagger:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/gateway/main.go -o ./docs
```

### Запуск проекта:

```bash
docker compose up --build
```

### MinIO Web UI:

* [http://localhost:9001](http://localhost:9001)
* Логин: `minioadmin`
* Пароль: `minioadmin`

---

## Алгоритм плагиата

Работа считается плагиатом, если:

* Уже существует другая работа по тому же заданию (совпадают assignment_id)
* Файл совпадает побайтово с ранее загруженным
* Работа принадлежит другому студенту

---

## Примеры запросов

### Отправка работы

```bash
curl -X POST http://localhost:8082/works \
  -F "student_id=student1" \
  -F "assignment_id=hw1" \
  -F "file=@./example.txt"
```

### Отчёты по заданию

```bash
curl "http://localhost:8082/assignments/reports?assignment_id=hw1"
```

### Облако слов

```bash
curl http://localhost:8082/works/wordcloud?work_id=abc-123 > cloud.png
```

---

## Форматы ответов

### Успех

```json
{
  "report": {
    "id": "...",
    "work_id": "...",
    "is_plagiarized": false,
    "status": "done",
    "created_at": "2025-12-10T10:00:00Z"
  }
}
```

### Ошибка

```json
{
  "error": {
    "code": "BAD_REQUEST",
    "message": "student_id is required"
  }
}
```
