package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-gin-gorm/database"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func setupRouter() *gin.Engine {
	database.ConnectToDatabase()
	router := gin.Default()
	RegisterCats(router.Group("/"))
	return router
}

// Test for GET /cats
func TestGetRoute(t *testing.T) {
	router := setupRouter()
	populateCats(database.DB)
	defer clearCats(database.DB)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/cats", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	// compare only some fields to avoid ID and timestamps
	var cats []database.Cat
	json.Unmarshal(w.Body.Bytes(), &cats)
	assert.Equal(t, 2, len(cats))
	assert.Equal(t, "Whiskers", cats[0].Name)
	assert.Equal(t, 2, cats[0].Age)
	assert.Equal(t, "Tabby", cats[0].Color)
	assert.Equal(t, "Mittens", cats[1].Name)
	assert.Equal(t, 4, cats[1].Age)
	assert.Equal(t, "Black", cats[1].Color)
}

// Test for GET /cats when no cats exist
func TestGetRouteNoCats(t *testing.T) {
	router := setupRouter()
	clearCats(database.DB)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/cats", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, "[]", w.Body.String())
}

// Test for POST /cats
func TestCreateCat(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()

	exampleCat := database.Cat{
		Name:  "test_cat",
		Age:   3,
		Color: "black",
	}
	catJson, _ := json.Marshal(exampleCat)
	req, _ := http.NewRequest("POST", "/cats", strings.NewReader(string(catJson)))
	router.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)
	// check only some fields to avoid ID and timestamps
	var createdCat database.Cat
	json.Unmarshal(w.Body.Bytes(), &createdCat)
	assert.Equal(t, exampleCat.Name, createdCat.Name)
	assert.Equal(t, exampleCat.Age, createdCat.Age)
	assert.Equal(t, exampleCat.Color, createdCat.Color)
}

// Test for PUT /cats/:id
func TestUpdateCat(t *testing.T) {
	router := setupRouter()
	populateCats(database.DB)
	defer clearCats(database.DB)

	w := httptest.NewRecorder()

	updatedCat := database.Cat{
		Name:  "UpdatedName",
		Age:   5,
		Color: "White",
	}
	catJson, _ := json.Marshal(updatedCat)
	req, _ := http.NewRequest("PUT", "/cats/1", strings.NewReader(string(catJson)))
	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	var returnedCat database.Cat
	json.Unmarshal(w.Body.Bytes(), &returnedCat)
	assert.Equal(t, updatedCat.Name, returnedCat.Name)
	assert.Equal(t, updatedCat.Age, returnedCat.Age)
	assert.Equal(t, updatedCat.Color, returnedCat.Color)
}

// Test for DELETE /cats/:id
func TestDeleteCat(t *testing.T) {
	router := setupRouter()
	populateCats(database.DB)
	defer clearCats(database.DB)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/cats/1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 204, w.Code)

	// Verify the cat was deleted
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/cats/1", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, 404, w.Code)
}

func populateCats(db *gorm.DB) {
	cats := []database.Cat{
		{Name: "Whiskers", Age: 2, Color: "Tabby"},
		{Name: "Mittens", Age: 4, Color: "Black"},
	}
	for _, cat := range cats {
		database.CreateCat(db, &cat)
	}
}

func clearCats(db *gorm.DB) {
	db.Exec("DELETE FROM cats")
}
