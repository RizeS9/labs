package main

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Category struct {
	ID       uint `gorm:"primaryKey"`
	Name     string
	Products []Product `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
type Product struct {
	ID         uint `gorm:"primaryKey"`
	Name       string
	Price      float64
	CategoryID uint
	Category   Category
}

func CreateCategory(db *gorm.DB, name string) (Category, error) {

	category := Category{
		Name: name,
	}

	result := db.Create(&category)

	return category, result.Error
}

func CreateProduct(db *gorm.DB, name string, price float64, categoryID uint) (Product, error) {

	var category Category

	if err := db.First(&category, categoryID).Error; err != nil {
		return Product{}, err
	}
	product := Product{
		Name:       name,
		Price:      price,
		CategoryID: categoryID,
	}

	result := db.Create(&product)

	return product, result.Error
}

func ReadProductsByCategory(db *gorm.DB, categoryID uint) ([]Product, error) {

	var products []Product
	result := db.Preload("Category").
		Where("category_id = ?", categoryID).
		Find(&products)

	return products, result.Error
}

func UpdateProductCategory(db *gorm.DB, productID uint, newCategoryID uint) error {

	var product Product

	if err := db.First(&product, productID).Error; err != nil {
		return err
	}
	var category Category

	if err := db.First(&category, newCategoryID).Error; err != nil {
		return err
	}
	product.CategoryID = newCategoryID

	return db.Save(&product).Error
}

func DeleteCategoryAndProducts(db *gorm.DB, categoryID uint) error {

	return db.Transaction(func(tx *gorm.DB) error {

		var category Category

		if err := tx.First(&category, categoryID).Error; err != nil {
			return err
		}
		if err := tx.Where("category_id = ?", categoryID).
			Delete(&Product{}).Error; err != nil {
			return err
		}
		return tx.Delete(&category).Error
	})
}

func TestORM(db *gorm.DB) {

	fmt.Println("Работа с ORM")

	fmt.Println("\n Создание категорий")

	weapons, err := CreateCategory(db, "Оружие")
	if err != nil {
		log.Fatal(err)
	}
	armor, err := CreateCategory(db, "Броня")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Создана категория:", weapons.Name)
	fmt.Println("Создана категория:", armor.Name)

	fmt.Println("\nСоздание продуктов")

	sword, err := CreateProduct(db, "Меч", 1500, weapons.ID)
	if err != nil {
		log.Fatal(err)
	}
	_, err = CreateProduct(db, "Лук", 2000, weapons.ID)
	if err != nil {
		log.Fatal(err)
	}
	_, err = CreateProduct(db, "Шлем", 1200, armor.ID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Созданы продукты: меч, лук, шлем")

	fmt.Println("\nПродукты категории Оружие")

	products, err := ReadProductsByCategory(db, weapons.ID)
	if err != nil {
		log.Fatal(err)
	}
	for _, product := range products {
		fmt.Printf("%s — %.2f\n", product.Name, product.Price)
	}
	fmt.Println("\n Обновление категории продукта")

	err = UpdateProductCategory(db, sword.ID, armor.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Продукт меч перемещён в категорию броня")

	fmt.Println("\nУдаление категории")

	err = DeleteCategoryAndProducts(db, weapons.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Категория оружие и все оставшиеся продукты удалены")

}

func main() {

	// Подключение к SQLite

	db, err := gorm.Open(sqlite.Open("lab.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	err = db.AutoMigrate(&Category{}, &Product{})
	if err != nil {
		log.Fatal(err)
	}
	TestORM(db)
}
