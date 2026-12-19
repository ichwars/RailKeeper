package api

import (
	"context"
	"sync"
	"time"

	"railkeeper/backend/internal/application"
)

const (
	passwordResetQueueCapacity = 32
	passwordResetJobTimeout    = 15 * time.Second
)

type passwordResetQueue struct {
	ctx     context.Context
	cancel  context.CancelFunc
	deliver func(context.Context, application.PasswordResetRequestInput)
	mu      sync.Mutex
	pending chan application.PasswordResetRequestInput
	done    chan struct{} // nil while idle
}

func newPasswordResetQueue(deliver func(context.Context, application.PasswordResetRequestInput)) *passwordResetQueue {
	ctx, cancel := context.WithCancel(context.Background())
	return &passwordResetQueue{
		ctx: ctx, cancel: cancel, deliver: deliver,
		pending: make(chan application.PasswordResetRequestInput, passwordResetQueueCapacity),
	}
}

func (q *passwordResetQueue) enqueue(input application.PasswordResetRequestInput) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.ctx.Err() != nil {
		return
	}
	select {
	case q.pending <- input:
		if q.done == nil {
			q.done = make(chan struct{})
			go q.run()
		}
	default:
		// Keep the acknowledgement independent of load from previous requests.
	}
}

func (q *passwordResetQueue) run() {
	for {
		q.mu.Lock()
		select {
		case input := <-q.pending:
			q.mu.Unlock()
			ctx, cancel := context.WithTimeout(q.ctx, passwordResetJobTimeout)
			q.deliver(ctx, input)
			cancel()
		default:
			close(q.done)
			q.done = nil
			q.mu.Unlock()
			return
		}
	}
}

func (q *passwordResetQueue) stop() {
	q.mu.Lock()
	q.cancel()
	for len(q.pending) > 0 {
		<-q.pending
	}
	done := q.done
	q.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (a *App) deliverPasswordReset(ctx context.Context, input application.PasswordResetRequestInput) {
	if a.authService == nil {
		return
	}
	result, err := a.authService.RequestPasswordReset(ctx, input)
	if err != nil {
		a.logger.Error("password reset request failed")
		return
	}
	if result.ResetToken == "" {
		return
	}
	mailer, publicURL := a.passwordResetMailer, a.publicURL
	if a.smtpSettingsService != nil {
		settingsMailer, configuredURL, err := a.smtpSettingsService.EffectiveMailer(ctx)
		if err != nil {
			a.logger.Error("smtp settings invalid")
		} else if settingsMailer != nil {
			mailer, publicURL = settingsMailer, configuredURL
		}
	}
	if mailer == nil {
		a.logger.Warn("password reset email disabled; reset request was not delivered")
		return
	}
	resetURL, err := application.PasswordResetURL(result.ResetToken, publicURL)
	if err != nil {
		a.logger.Error("password reset email disabled because public URL is invalid")
		return
	}
	if err := mailer.SendPasswordReset(ctx, input.Email, resetURL, result.ExpiresAt); err != nil {
		// SMTP diagnostics can include the recipient or message, which contains the reset token.
		a.logger.Error("password reset email failed")
	}
}
