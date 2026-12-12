# Astro-bullshit

![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go)
![Redis](https://img.shields.io/badge/Redis-Cache-DC382D?style=flat-square&logo=redis)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker)
![Caddy](https://img.shields.io/badge/Caddy-Reverse_Proxy-1F88C6?style=flat-square&logo=caddy)
![Yandex AI](https://img.shields.io/badge/Yandex_AI-Studio-FF0000?style=flat-square)

> **Astro-bullshit** — микросервис для генерации гиперболизированных IT-советов по дате рождения и знаку зодиака.

Это пет-проект, созданный с целью высмеять корпоративный язык, эзотерику, тарологию и всё то, к чему сейчас прибегают рекрутеры крупных СНГ IT-компаний. Сервис использует **Yandex AI Studio** (LLM) для генерации текста.

---

## Фичи проекта

*   **Валидация:** Если дата рождения не совпадает с выбранным знаком зодиака или в роле указана шутка/рандомный набор букв, сервис намеренно выдаёт «плохой» гороскоп (риск 99%, HTTP 500).
*   **Защита нейросети:** Чтобы не положить Yandex и не получить ошибку, одновременные запросы к ИИ ограничены с помощью `golang.org/x/sync/semaphore`.
*   **Склейка запросов:** Если 10 человек одновременно просят гороскоп для одного знака зодиака, сервис использует `golang.org/x/sync/singleflight` и делает только 1 запрос к ИИ, отдавая результат всем.
*   **Кэш:** Успешные ответы сохраняются в Redis с TTL.
*   **Отказоустойчивость:** Если нейросеть сгенерирует невалидный JSON (такое бывает), сервис не падает, а отдаёт fallback-заглушку.
*   **Метрики:** Поддержка Prometheus (время ответа ИИ, ошибки парсинга, количество склеенных запросов).
*   **Фронтенд:** Используется Caddy для отдачи статики и проксирования запросов. Благодаря этому фронтенд и бэкенд живут на одном домене, и браузер не блокирует запросы (CORS не срабатывает).

---

## Настройка окружения

Скопируйте `.env.example` в `.env` и заполните данные для Yandex Cloud и Redis. Если этого не сделать, сервис не запустится.

```bash
cp .env.example .env
# Отредактируйте .env
```

---

## Запуск

Для запуска есть удобные инструкции в `Makefile`. Запуск выполняется в строго указанном порядке.

### 1. Локальная разработка (без Docker для Go)

1.  Запуск Redis:
    ```bash
    make env-up
    ```
2.  Проброс портов (чтобы не выставлять Redis наружу):
    ```bash
    make env-port-forward
    ```
3.  Запуск Go-сервиса:
    ```bash
    make run
    ```

### 2. Полноценный запуск (Docker Compose)

1.  Запуск Redis:
    ```bash
    make env-up
    ```
2.  Сборка и запуск Go-сервиса:
    ```bash
    make app-deploy
    ```
3.  Запуск веб-страницы (Caddy):
    ```bash
    make web-deploy
    ```

*   **Опционально (Мониторинг):**
    Запуск Prometheus и Grafana:
    ```bash
    make metrics-up
    ```
    *(Grafana: `http://localhost:3000`, логин: `admin`, пароль: `admin`)*.

---

## API

### `POST /astro`
Генерирует ежедневный гороскоп.

**Request:**
```json
{
  "date_born": "2007-08-12",
  "zodiac": "Телец",
  "role": "Backend"
}
```

**Response:**
```json
{
  "zodiac": "Лев",
  "advice": "Новолуние в четверг запустило сегфолт в твоей чакральной прошивке...",
  "prod_crash_risk": "97%",
  "lucky_http_status": "503 Service Unavailable",
  "karmic_stack": "Legacy C++98, мёртвый ROS-нод и техдолг"
}
```
---
## Демо
### Успешный правильный запрос
![Успешный правильный запрос](readme-assets/good-answer.png)
### Успешный неправильный запрос
![Успешный неправильный запрос](readme-assets/bad-answer2.png)
