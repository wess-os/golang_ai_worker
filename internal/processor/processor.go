package processor

import (
	"database/sql"
	"log"

	"github.com/wess-os/golang_ai_worker/internal/database"
)

type Task struct {
	ID     int    `json:"id"`
	Prompt string `json:"prompt"`
}

func StartPool(db *sql.DB, numWorkers int, taskChan <-chan Task) {
	for i := 1; i <= numWorkers; i++ {
		go worker(i, db, taskChan)
	}
	log.Printf("Worker Pool started with %d workers", numWorkers)
}

func worker(id int, db *sql.DB, tasks <-chan Task) {
	for task := range tasks {
		log.Printf("[Worker %d] Starting Task %d: '%s'", id, task.ID, task.Prompt)

		result, err := CallGemini(task.Prompt)
		if err != nil {
			log.Printf("[Worker %d] Error on task %d: %v", id, task.ID, err)
			continue
		}

		err = database.SaveResult(db, task.ID, task.Prompt, result)
		if err != nil {
			log.Printf("[Worker %d] Error on saving result for task %d: %v", id, task.ID, err)
			continue
		}

		log.Printf("[Worker %d] Task %d completed! Result:\n%s\n", id, task.ID, result)
	}
}
