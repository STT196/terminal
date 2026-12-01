package main

// An example Bubble Tea server. This will put an ssh session into alt screen
// and continually print up to date terminal information.

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/muesli/termenv"

	"github.com/terminaldotshop/terminal/go/pkg/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/recover"
)

type PasswordState int

const (
	PasswordSkip PasswordState = iota
	PasswordPossible
	PasswordWaiting
	PasswordAccepted
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-signalChan
		cancel()
	}()
	sshPort := os.Getenv("SSH_PORT")
	if sshPort == "" {
		sshPort = "2222"
	}

	hostKey := wish.WithHostKeyPEM([]byte(os.Getenv("SSH_HOST_KEY")))
	if path := os.Getenv("SSH_HOST_KEY_FILE"); path != "" {
		hostKey = ssh.HostKeyFile(path)
	} else if os.Getenv("SSH_HOST_KEY") == "" {
		log.Fatal("Configure SSH_HOST_KEY_FILE or SSH_HOST_KEY for the portfolio")
	}

	connections := make(chan struct{}, 16)
	sessions := make(chan struct{}, 16)
	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort("0.0.0.0", sshPort)),
		hostKey,
		wish.WithIdleTimeout(90*time.Second),
		wish.WithMaxTimeout(15*time.Minute),
		ssh.WrapConn(func(ctx ssh.Context, conn net.Conn) net.Conn {
			select {
			case connections <- struct{}{}:
				context.AfterFunc(ctx, func() { <-connections })
				return conn
			default:
				return nil
			}
		}),
		// Public guest access is intentional: sessions expose only the portfolio.
		// No authentication hooks, forwarding handlers, or subsystems are installed.
		wish.WithMiddleware(
			recover.Middleware(
				bubbletea.Middleware(teaHandler),
				activeterm.Middleware(), // Bubble Tea apps usually require a PTY.
				func(next ssh.Handler) ssh.Handler {
					return func(session ssh.Session) {
						select {
						case sessions <- struct{}{}:
							defer func() { <-sessions }()
							next(session)
						default:
							wish.Fatalln(session, "Portfolio busy; try again shortly.")
						}
					}
				},
			),
		),
	)
	if err != nil {
		log.Fatal("Could not start server", "error", err)
	}

	log.Info("Starting SSH server", "port", sshPort)
	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("Could not start server", "error", err)
			cancel()
		}
	}()

	<-ctx.Done()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	if err := s.Shutdown(shutdownCtx); err != nil {
		_ = s.Close()
	}
	slog.Info("Shutting down server")
}

type sshOutput struct {
	ssh.Session
}

func (s *sshOutput) Write(p []byte) (int, error) {
	return s.Session.Write(p)
}

func (s *sshOutput) Read(p []byte) (int, error) {
	return s.Session.Read(p)
}

func (s *sshOutput) Fd() uintptr {
	return 0
}

// You can wire any Bubble Tea model up to the middleware with a function that
// handles the incoming ssh.Session. Here we just grab the terminal info and
// pass it to the new model. You can also return tea.ProgramOptions (such as
// tea.WithAltScreen) on a session by session basis.
func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	sessionBridge := &sshOutput{
		Session: s,
	}
	renderer := bubbletea.MakeRenderer(sessionBridge)
	command := s.Command()

	// Get client IP address from the SSH session
	clientAddr := s.RemoteAddr().String()
	host, _, _ := net.SplitHostPort(clientAddr)

	if pty.Term == "xterm-ghostty" {
		renderer.SetColorProfile(termenv.TrueColor)
	}

	model, err := tui.NewModel(renderer, "", true, &host, command)
	if err != nil {
		return nil, []tea.ProgramOption{}
	}
	return model, []tea.ProgramOption{tea.WithAltScreen()}
}
