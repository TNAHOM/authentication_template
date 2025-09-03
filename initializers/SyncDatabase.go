package initializers

import (
	"log"

	"github.com/TNAHOM/ATS-system2/models"
)

func SyncDatabase() {
	err := DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}
}
