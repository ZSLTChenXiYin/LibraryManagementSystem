package repository

import (
	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/pkg/errors"
	"LibraryManagementSystem/pkg/model"

	"gorm.io/gorm"
)

func CreateBook(title string, author string, isbn string, category string, total_copies uint, available_copies uint) error {
	m := model.Book{
		Title:           title,
		Author:          author,
		ISBN:            isbn,
		Category:        category,
		TotalCopies:     total_copies,
		AvailableCopies: available_copies,
	}

	return repo.DB().Create(&m).Error
}

func FirstBook(id uint) (*model.Book, error) {
	m := &model.Book{}

	if err := repo.DB().First(m, id).Error; err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	return m, nil
}

func FirstBookByISBN(isbn string) (*model.Book, error) {
	m := &model.Book{}

	if err := repo.DB().Where("isbn = ?", isbn).First(&m).Error; err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	return m, nil
}

func UpdatesBookCopies(id uint, total_copies int, available_copies int) error {
	um := map[string]any{}
	if total_copies != -1 {
		um["total_copies"] = total_copies
	}
	if available_copies != -1 {
		um["available_copies"] = available_copies
	}

	if err := repo.DB().Model(&model.Book{}).Where("id = ?", id).Updates(um).Error; err != nil {
		return errors.NewNonStandardError(err)
	}

	return nil
}

// 获取借阅数量排名
func FindBooksByBorrowCount(page uint, size uint) ([]model.Book, []uint, error) {
	var books []model.Book
	var borrow_counts []uint

	// 参数校验
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 10
	}
	if size > 100 {
		size = 100 // 限制最大每页数量
	}
	offset := (page - 1) * size

	var ranks []struct {
		BookID      uint
		BorrowCount int64
	}

	err := repo.DB().Model(&model.Borrow{}).
		Select("book_id, COUNT(*) as borrow_count").
		Where("deleted_at IS NULL").
		Group("book_id").
		Order("borrow_count DESC").
		Offset(int(offset)).
		Limit(int(size)).
		Scan(&ranks).Error

	if err != nil {
		return nil, nil, err
	}

	if len(ranks) == 0 {
		return books, borrow_counts, nil
	}

	books = make([]model.Book, len(ranks))
	borrow_counts = make([]uint, len(ranks))
	for index, rank := range ranks {
		book, err := FirstBook(rank.BookID)
		if err != nil {
			return nil, nil, err
		}

		books[index] = *book
		borrow_counts[index] = uint(rank.BorrowCount)
	}

	return books, borrow_counts, nil
}

func FindBook(page uint, size uint) ([]model.Book, error) {
	var books []model.Book

	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 10
	}

	offset := (page - 1) * size

	if err := repo.DB().Offset(int(offset)).Limit(int(size)).Find(&books).Error; err != nil {
		return nil, errors.NewNonStandardError(err)
	}

	return books, nil
}

func UpdatesBook(id uint, title *string, author *string, isbn *string, category *string, total_copies int, available_copies int) error {
	um := map[string]any{}
	if title != nil {
		um["title"] = *(title)
	}
	if author != nil {
		um["author"] = *(author)
	}
	if isbn != nil {
		um["isbn"] = *(isbn)
	}
	if category != nil {
		um["category"] = *(category)
	}
	if total_copies != -1 {
		um["total_copies"] = total_copies
	}
	if available_copies != -1 {
		um["available_copies"] = available_copies
	}

	log.StdLogger().Debugf("id: %v", id)
	log.StdLogger().Debugf("更新图书信息: %v", um)

	return repo.DB().Model(&model.Book{}).
		Where("id = ?", id).
		Updates(um).Error
}

func DeleteBook(id uint) error {
	return repo.DB().Delete(&model.Book{
		Model: gorm.Model{
			ID: id,
		},
	}).Error
}
