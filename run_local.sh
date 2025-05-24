# Загружаем переменные окружения из .env файла, если он существует
if [ -f .env ]; then
    echo "Загружаем переменные окружения из .env файла"
    export $(grep -v '^#' .env | xargs)
fi

# Устанавливаем переменные окружения для локальной разработки, если они не заданы
export POSTGRES_HOST=${POSTGRES_HOST:-localhost}
export POSTGRES_PORT=${POSTGRES_PORT:-5433}
export POSTGRES_USER=${POSTGRES_USER:-postgres}
export POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-postgres}
export POSTGRES_DB=${POSTGRES_DB:-postgres}
export REDIS_HOST=${REDIS_HOST:-localhost}
export REDIS_PORT=${REDIS_PORT:-6379}

# Проверяем наличие DEEPL_API_KEY
if [ -z "$DEEPL_API_KEY" ]; then
    echo "ВНИМАНИЕ: Переменная DEEPL_API_KEY не установлена. Функции перевода будут недоступны."
else
    echo "DEEPL_API_KEY установлен."
fi

# Запускаем приложение
echo "Запуск приложения в режиме разработки..."
go run ./cmd/api/main.go -config ./config