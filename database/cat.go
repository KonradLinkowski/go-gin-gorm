package database

import "gorm.io/gorm"

type Cat struct {
	gorm.Model
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Color string `json:"color"`
}

func CreateCat(db *gorm.DB, cat *Cat) error {
	return db.Create(cat).Error
}

func GetCats(db *gorm.DB) ([]Cat, error) {
	var cats []Cat
	err := db.Find(&cats).Error
	return cats, err
}

func GetCatByID(db *gorm.DB, id uint) (*Cat, error) {
	var cat Cat
	err := db.First(&cat, id).Error
	return &cat, err
}

func UpdateCat(db *gorm.DB, id uint, cat *Cat) error {
	cat.ID = id
	return db.Save(cat).Error
}

func DeleteCat(db *gorm.DB, id uint) error {
	return db.Delete(&Cat{}, id).Error
}
