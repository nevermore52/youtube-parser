# YouTube Channel Contact Parser

Парсер контактов YouTube каналов на Go + PostgreSQL.

## Возможности

- 🔍 Поиск каналов по ключевым словам (одно или несколько)
- 📧 Извлечение email адресов из описания каналов
- 🔗 Сбор ссылок на соцсети (Twitter, Instagram, Facebook, Telegram)
- 🌍 Получение информации о канале (подписчики, видео, страна)
- 📊 Экспорт в Excel (.xlsx) или текстовый файл (.txt)
- 💾 Сохранение в PostgreSQL для повторного использования

## Требования

- Go 1.21+
- PostgreSQL 12+
- YouTube Data API v3 ключ

## Установка

1. Клонируйте репозиторий и перейдите в папку:
```bash
cd "pars youtube"
```

2. Установите зависимости:
```bash
go mod tidy
```

3. Создайте базу данных PostgreSQL:
```sql
CREATE DATABASE youtube_parser;
```

4. Настройте переменные окружения:
```bash
# Windows PowerShell
$env:DATABASE_URL="postgres://postgres:your_password@localhost:5432/youtube_parser?sslmode=disable"
$env:YOUTUBE_API_KEY="your_youtube_api_key"

# Linux/Mac
export DATABASE_URL="postgres://postgres:your_password@localhost:5432/youtube_parser?sslmode=disable"
export YOUTUBE_API_KEY="your_youtube_api_key"
```

5. Соберите приложение:
```bash
go build -o youtube-parser.exe ./cmd
```

## Получение YouTube API ключа

1. Перейдите на [Google Cloud Console](https://console.cloud.google.com/)
2. Создайте новый проект или выберите существующий
3. Включите YouTube Data API v3
4. Создайте API ключ в разделе Credentials
5. Скопируйте ключ в переменную окружения `YOUTUBE_API_KEY`

## Использование

### Инициализация базы данных

```bash
./youtube-parser init
```

### Поиск каналов

```bash
# Поиск по одному ключевому слову
./youtube-parser search -k "программирование"

# Поиск по нескольким ключевым словам
./youtube-parser search -k "golang,tutorial" -m 100

# Параметры:
#   -k, --keywords   Ключевые слова для поиска (обязательно)
#   -m, --max        Максимальное количество каналов (по умолчанию 50)
```

### Экспорт данных

```bash
# Экспорт в Excel
./youtube-parser export -o channels -t excel

# Экспорт в текстовый файл
./youtube-parser export -o channels -t txt

# Экспорт только email адресов
./youtube-parser export -o emails -e

# Параметры:
#   -o, --output       Имя выходного файла (без расширения)
#   -t, --type         Тип файла: excel, txt
#   -e, --emails-only  Экспортировать только email адреса
```

## Структура проекта

```
pars youtube/
├── cmd/
│   └── main.go          # Точка входа, CLI команды
├── config/
│   └── config.go        # Конфигурация приложения
├── database/
│   ├── database.go      # Подключение к БД
│   └── schema.sql       # SQL схема
├── exporter/
│   └── exporter.go      # Экспорт в Excel/TXT
├── models/
│   └── models.go        # Модели данных
├── parser/
│   └── youtube.go       # Парсер YouTube API
├── repository/
│   └── repository.go    # Работа с БД
├── .env.example         # Пример переменных окружения
├── go.mod               # Go модуль
└── README.md            # Документация
```

## Лимиты YouTube API

- Бесплатная квота: 10,000 единиц в день
- Поиск: 100 единиц за запрос
- Получение канала: 1 единица за запрос

При поиске 100 каналов будет использовано примерно 200-300 единиц квоты.

## Лицензия

MIT
