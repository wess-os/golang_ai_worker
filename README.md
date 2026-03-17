# Golang AI Worker 🤖

An asynchronous, concurrent background worker built in **Go (Golang)** that consumes tasks from a Redis queue, processes them using the **Google Gemini AI API (LLM)**, and persists the generated results into a **MySQL** database.

This project was built to demonstrate advanced Software Engineering concepts such as Concurrency (Goroutines & Channels), Worker Pools, Graceful Shutdowns, and Dockerized infrastructure.

## 🏗️ Architecture
1. **Queue (Redis):** Receives JSON payloads containing a Task ID and an AI Prompt.
2. **Consumer (Go):** Continuously listens to the Redis queue using a blocking pop (`BLPop`).
3. **Worker Pool (Go):** A controlled pool of Goroutines processes multiple tasks concurrently, communicating via Channels.
4. **AI Processor:** Integrates with Google's Generative AI API (Gemini-pro) to process the natural language prompts.
5. **Database (MySQL):** The final AI responses are permanently stored in a relational database.

## 🚀 Technologies Used
* **Language:** Go 1.21+
* **Infrastructure:** Docker & Docker Compose
* **Database:** MySQL 8.0
* **Message Broker:** Redis 7 (Alpine)
* **AI Provider:** Google Gemini API

## ⚙️ Getting Started

### Prerequisites
Make sure you have [Go](https://go.dev/), [Docker](https://www.docker.com/), and `make` installed on your machine. You will also need a free API Key from Google AI Studio.

### 1. Setup Environment Variables
Clone the repository and create your `.env` file based on the provided example:
```bash
cp .env.example .env
```

Open .env and insert your Google Gemini API Key:
```bash
AI_API_KEY=your_google_api_key_here
```

### 2. Start the Infrastructure
Use the provided Makefile to start the MySQL and Redis containers in the background:
```bash
make up
```

### 3. Run the Worker
Start the Go application. The worker will connect to the database, perform auto-migrations, and start listening to the queue:
```bash
make run
```

### 4. Send a Test Task
Open a new terminal session and inject a task directly into the Redis queue using Docker:
```bash
docker exec -it worker-redis redis-cli LPUSH ai_tasks_queue '{"id": 1, "prompt": "Summarize the concept of Clean Architecture in one sentence."}'
```
Watch your Go worker pick up the task, process it via the AI, and save it to MySQL!

## 🧪 Running Tests

To run the unit tests, simply execute:
```bash
make test
```

## 📝 License
This project is open-source and available under the MIT License.