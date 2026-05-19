package filters

import "github.com/google/uuid"

// ListFilter — пагинация и опциональные фильтры для списка подписок.
type ListFilter struct {
	Page        int64
	PageSize    int64
	UserID      *uuid.UUID
	ServiceName *string
}
