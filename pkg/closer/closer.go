package closer

import (
	"context"
	"fmt"
	"sync"

	"github.com/rs/zerolog"
)

type step struct {
	name string
	fn   func(context.Context) error
}

// Closer регистрирует функции освобождения ресурсов и вызывает их при завершении (LIFO).
type Closer struct {
	logger *zerolog.Logger
	mu     sync.Mutex
	steps  []step
}

func New(logger *zerolog.Logger) *Closer {
	return &Closer{logger: logger}
}

// Add добавляет шаг закрытия. Порядок вызова при Close — обратный порядку регистрации.
func (c *Closer) Add(name string, fn func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.steps = append(c.steps, step{name: name, fn: fn})
}

// Close выполняет все зарегистрированные шаги. Ошибки логируются, остальные шаги продолжают выполняться.
func (c *Closer) Close(ctx context.Context) error {
	c.mu.Lock()
	steps := make([]step, len(c.steps))
	copy(steps, c.steps)
	c.mu.Unlock()

	if len(steps) == 0 {
		c.logger.Info().Msg("shutdown: no resources to close")
		return nil
	}

	c.logger.Info().Int("steps", len(steps)).Msg("shutdown: starting graceful shutdown")

	var firstErr error
	for i := len(steps) - 1; i >= 0; i-- {
		s := steps[i]
		c.logger.Info().Str("resource", s.name).Msg("shutdown: closing")

		if err := s.fn(ctx); err != nil {
			c.logger.Error().Err(err).Str("resource", s.name).Msg("shutdown: close failed")
			if firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", s.name, err)
			}
			continue
		}

		c.logger.Info().Str("resource", s.name).Msg("shutdown: closed successfully")
	}

	if firstErr != nil {
		c.logger.Warn().Err(firstErr).Msg("shutdown: completed with errors")
		return firstErr
	}

	c.logger.Info().Msg("shutdown: all resources closed successfully")
	return nil
}
