package main

import (
	"fmt"
	"strconv"
)

const pageGap = 0

func parsePage(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 {
		return 0, fmt.Errorf("invalid page")
	}
	return page, nil
}

func pageOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}

func totalPages(count, pageSize, current int, hasMore bool) int {
	total := (count + pageSize - 1) / pageSize
	if total < current {
		total = current
	}
	if hasMore && total == current {
		total++
	}
	return total
}

func pageWindow(current, total, radius int) []int {
	if total < 1 {
		return nil
	}

	pages := []int{1}
	start := max(2, current-radius)
	end := min(total-1, current+radius)
	if start == 3 {
		start = 2
	}
	if end == total-2 {
		end = total - 1
	}

	if start > 2 {
		pages = append(pages, pageGap)
	}
	for page := start; page <= end; page++ {
		pages = append(pages, page)
	}
	if end < total-1 {
		pages = append(pages, pageGap)
	}
	if total > 1 {
		pages = append(pages, total)
	}
	return pages
}
