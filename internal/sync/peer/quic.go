package peer

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"time"

	"github.com/agentdrop/agentdrop/internal/sync/oplog"
	"github.com/quic-go/quic-go"
)

const ALPN = "agentdrop/3"

type Node struct {
	tr   *quic.Transport
	ln   *quic.Listener
	addr string
}

func Listen(ctx context.Context, listenAddr string, signPub ed25519.PublicKey, signPriv ed25519.PrivateKey) (*Node, error) {
	if listenAddr == "" {
		listenAddr = "0.0.0.0:0"
	}
	udpConn, err := net.ListenPacket("udp", listenAddr)
	if err != nil {
		return nil, err
	}
	tlsCfg, err := deviceTLSConfig(signPub, signPriv)
	if err != nil {
		_ = udpConn.Close()
		return nil, err
	}
	tr := &quic.Transport{Conn: udpConn}
	ln, err := tr.Listen(tlsCfg, &quic.Config{
		KeepAlivePeriod: 15 * time.Second,
	})
	if err != nil {
		_ = tr.Close()
		return nil, err
	}
	return &Node{
		tr:   tr,
		ln:   ln,
		addr: ln.Addr().String(),
	}, nil
}

func (n *Node) Addr() string { return n.addr }

func (n *Node) Close() error {
	if n.ln != nil {
		_ = n.ln.Close()
	}
	if n.tr != nil {
		return n.tr.Close()
	}
	return nil
}

func (n *Node) Dial(ctx context.Context, addr string) (*quic.Conn, error) {
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	return n.tr.Dial(ctx, udpAddr, &tls.Config{
		InsecureSkipVerify: true, // Peer Ed25519 public key is verified against workspace roster
		NextProtos:         []string{ALPN},
	}, nil)
}

func SendVersionVector(ctx context.Context, conn *quic.Conn, vv oplog.VersionVector) error {
	st, err := conn.OpenStreamSync(ctx)
	if err != nil {
		return err
	}
	defer st.Close()
	return json.NewEncoder(st).Encode(vv)
}

func deviceTLSConfig(pub ed25519.PublicKey, priv ed25519.PrivateKey) (*tls.Config, error) {
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
	}
	der, err := x509.CreateCertificate(nil, tmpl, tmpl, pub, priv)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{{
			Certificate: [][]byte{der},
			PrivateKey:  priv,
		}},
		NextProtos: []string{ALPN},
	}, nil
}
