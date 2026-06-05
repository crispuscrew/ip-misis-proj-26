# Многоступенчатая сборка stockpile-sim.
# Stage 1 - компиляция статического бинаря в образе Go.
# Stage 2 - минимальный runtime-образ scratch (только бинарь, ~несколько МБ).

# --- build stage ---
FROM docker.io/library/golang:1.22-alpine AS build

WORKDIR /src

# Зависимостей у проекта нет (только stdlib), но шаг оставлен для кэширования
# слоёв на случай их появления.
COPY go.mod ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Статическая сборка без CGO: пригодна для запуска в scratch.
RUN CGO_ENABLED=0 GOOS=linux go build \
        -trimpath -ldflags="-s -w" \
        -o /out/stockpile-sim ./cmd/stockpile/

# --- runtime stage ---
FROM scratch

COPY --from=build /out/stockpile-sim /stockpile-sim

# По умолчанию - сравнение алгоритмов; команду можно переопределить:
#   podman run --rm localhost/stockpile-sim:latest export /data
ENTRYPOINT ["/stockpile-sim"]
CMD ["run"]
