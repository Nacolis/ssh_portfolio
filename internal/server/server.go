package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"

	"github.com/nacolis/ssh_portfolio/internal/ui"
	"github.com/nacolis/ssh_portfolio/internal/ui/theme"
)

type Config struct {
	Host       string
	Port       int
	HostKeyDir string
}

func DefaultConfig() Config {
	return Config{
		Host:       "0.0.0.0",
		Port:       2222,
		HostKeyDir: ".ssh",
	}
}

func Start(cfg Config) error {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	s, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(cfg.HostKeyDir+"/id_ed25519"),
		wish.WithIdleTimeout(2*time.Minute),
		wish.WithMaxTimeout(10*time.Minute),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			loggingMiddleware(),
		),
	)
	if err != nil {
		return fmt.Errorf("could not create server: %w", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	log.Info("Starting SSH server", "addr", addr)

	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("Server error", "err", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Shutting down…")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.Shutdown(ctx)
}

func teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := sess.Pty()
	renderer := bubbletea.MakeRenderer(sess)
	t := theme.New(renderer)
	m := ui.New(t)

	m = m.WithSize(pty.Window.Width, pty.Window.Height)

	return m, []tea.ProgramOption{tea.WithAltScreen()}
}

func loggingMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			remoteAddr := opcional(sess.RemoteAddr())
			log.Info("Connection",
				"user", sess.User(),
				"addr", remoteAddr,
			)
			next(sess)
			log.Info("Disconnected",
				"user", sess.User(),
				"addr", remoteAddr,
			)
		}
	}
}

func opcional(addr net.Addr) string {
	if addr == nil {
		return "unknown"
	}
	return addr.String()
}
