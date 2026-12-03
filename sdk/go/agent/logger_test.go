package agent

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/carlmjohnson/be"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/synadia-io/nex/models"
)

func TestLogCapturePublishesWithHeaders(t *testing.T) {
	ns, err := server.NewServer(&server.Options{Port: -1})
	be.NilErr(t, err)
	ns.Start()
	t.Cleanup(ns.Shutdown)
	be.True(t, ns.ReadyForConnections(5*time.Second))
	nc, err := nats.Connect(ns.ClientURL())
	be.NilErr(t, err)
	t.Cleanup(nc.Close)

	sub, err := nc.SubscribeSync(models.AgentEmitLogSubject("ns1", "w1", models.LogOutStdout))
	be.NilErr(t, err)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	n, err := NewAgentLogCapture(nc, logger, models.LogOutStdout, "a1", "w1", "ns1").Write([]byte("hello\n"))
	be.NilErr(t, err)
	be.Equal(t, 6, n)

	m, err := sub.NextMsg(2 * time.Second)
	be.NilErr(t, err)
	be.Equal(t, "hello\n", string(m.Data))
	be.Equal(t, "ns1", m.Header.Get(models.NexNamespaceMetaKey))
}
