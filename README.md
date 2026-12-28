# Bimodal Multicast: A Transport-Agnostic Gossip Library in Go

![Build](https://github.com/rstefan1/bimodal-multicast/workflows/Build/badge.svg?branch=master)
[![GoDoc](https://godoc.org/github.com/rstefan1/bimodal-multicast?status.svg)](https://godoc.org/github.com/rstefan1/bimodal-multicast)

## Abstract

Disseminating information reliably to a large group of processes is a
fundamental problem in distributed computing. Protocols that offer strong
delivery guarantees tend to degrade as the group grows or as individual
participants slow down, whereas best-effort protocols scale well but offer no
means of recovering lost messages. Bimodal Multicast [[1]](#ref-1) addresses this
tension with a probabilistic approach, in which processes periodically exchange
summaries of their message histories and repair the differences they detect.

This repository presents a Go implementation of the gossip-based repair
(*anti-entropy*) phase of Bimodal Multicast. The library is independent of the
underlying transport, accepts arbitrary JSON-serialisable payloads, disseminates
membership changes through the same mechanism as application messages, and
notifies the application of synchronised messages through user-defined callbacks.

**Keywords:** bimodal multicast, gossip protocols, epidemic algorithms,
anti-entropy, reliable multicast, distributed systems, Go

## Contents

1. [Introduction](#1-introduction)
2. [Background](#2-background)
3. [System Model](#3-system-model)
4. [Protocol Description](#4-protocol-description)
5. [Architecture and Implementation](#5-architecture-and-implementation)
6. [Usage](#6-usage)
7. [Functional Validation](#7-functional-validation)
8. [Future Work](#8-future-work)
9. [References](#references)

## 1. Introduction

In a group of cooperating processes, a message produced by one member must often
reach all the others despite message loss, process failures and changes in group
membership. Centralised or acknowledgement-based solutions concentrate load on
the sender and make progress dependent on the slowest participants. Gossip
protocols distribute this responsibility: each process repeatedly contacts a few
randomly chosen peers, and information spreads through the group much as an
epidemic spreads through a population [[2]](#ref-2), [[3]](#ref-3).

The library makes this model available to Go applications. Its main
characteristics are:

- **Transport independence.** Communication is delegated to a two-method
  interface, so the protocol can run over HTTP, a message bus or a simulated
  network.
- **Unified dissemination.** Application messages and peer additions or removals
  are propagated by the same gossip mechanism.
- **Bounded message history.** Each node retains messages in a buffer whose
  capacity is set by the application.
- **Reactive integration.** Messages may be associated with callbacks, which are
  executed on the nodes that receive them.

## 2. Background

Epidemic algorithms were introduced by Demers et al. [[2]](#ref-2) for maintaining
replicated databases. In the *anti-entropy* scheme, each site regularly selects
another site at random and resolves the differences between the two copies.

Birman et al. [[1]](#ref-1) built on this idea in Bimodal Multicast, also known as
*pbcast*. The protocol comprises two phases:

1. an unreliable, best-effort multicast that delivers the message to most
   processes; and
2. an anti-entropy phase, organised in rounds, in which processes detect and
   recover the messages they have missed.

The name refers to the resulting delivery distribution: with high probability a
message reaches almost all processes or almost none, while intermediate outcomes
are very unlikely.

**Scope of this implementation.** The library implements the second phase only.
There is no initial best-effort multicast; a new message is stored locally and
spreads exclusively through gossip. The delivery analysis in [[1]](#ref-1) assumes
both phases and should therefore not be transferred to this library without
further justification.

## 3. System Model

The system is a group of nodes that communicate by message passing. The following
assumptions apply:

- **Addressing.** Each node is identified by a unique string, which its peers use
  as a destination address.
- **Membership.** Each node maintains a local list of peers. This view may be
  partial, and views may differ between nodes.
- **Communication.** Messages may be lost, delayed or reordered. The library does
  not retransmit a failed send; missing messages are detected again in later
  rounds.
- **Failures.** Nodes may stop. Malicious behaviour is not considered, and
  exchanges are neither authenticated nor encrypted by the library.
- **Time.** Rounds are local and unsynchronised. Messages are ordered by the
  timestamp assigned at their origin, so buffer order depends on how closely the
  nodes' clocks agree.

## 4. Protocol Description

### 4.1 Notation

| Symbol  | Meaning                                                |
|---------|--------------------------------------------------------|
| $P_i$   | The set of peers known to node $i$                     |
| $B_i$   | The message buffer of node $i$                         |
| $D_i$   | The digest of $B_i$, i.e. the identifiers it contains  |
| $\beta$ | The fan-out factor, with $0 < \beta < 1$               |
| $f_i$   | The number of peers contacted by node $i$ in a round   |

### 4.2 Gossip Rounds

At the start of each round, node $i$ computes its fan-out:

$$
f_i =
\begin{cases}
0 & \text{if } P_i = \emptyset \text{ or } B_i = \emptyset \\
\lfloor \beta \cdot |P_i| \rfloor + 1 & \text{otherwise}
\end{cases}
$$

It then selects $f_i$ distinct peers uniformly at random and sends each of them its
digest. For any other node $j$ that receives this digest, the messages to be
recovered are those in the set difference $D_i \setminus D_j$.

### 4.3 Message Exchange

Reconciliation involves three message types:

1. **Gossip.** Node $i$ sends $D_i$ to a selected peer $j$.
2. **Solicitation.** If $D_i \setminus D_j \neq \emptyset$, node $j$ requests the
   missing identifiers from node $i$.
3. **Synchronization.** Node $i$ returns the requested messages that are still in
   its buffer. Node $j$ stores them and runs the associated callbacks.

```mermaid
sequenceDiagram
    participant I as Node i
    participant J as Node j
    I->>J: Gossip (digest of i)
    Note over J: Compare digests
    opt Messages are missing at j
        J->>I: Solicitation (missing identifiers)
        I->>J: Synchronization (requested messages)
        Note over J: Update buffer, run callbacks
    end
```

A payload is transmitted only on request; the periodic traffic consists of
identifiers alone. Each exchange updates the receiver of the digest. The sender
obtains the messages it lacks when it is, in turn, selected by a peer.

### 4.4 Pseudocode

```text
every RoundDuration, at node i:
    S ← f_i distinct peers chosen at random from P_i
    for each j in S:
        send GOSSIP(D_i) to j

upon receiving GOSSIP(D) from i, at node j:
    M ← D \ D_j
    if M ≠ ∅:
        send SOLICITATION(M) to i

upon receiving SOLICITATION(M) from j, at node i:
    send SYNCHRONIZATION({ m ∈ B_i : id(m) ∈ M }) to j

upon receiving SYNCHRONIZATION(E), at node j:
    for each m in E:
        add m to B_j
        run the callback associated with m, if any
```

## 5. Architecture and Implementation

The public API is provided by the `pkg/bmmc` package. The host application
supplies the transport and forwards incoming requests to the protocol handlers.

```mermaid
flowchart LR
    App[Application] -->|AddMessage, AddPeer| Core[Protocol core]
    Core -->|callbacks| App
    Core <--> MB[(Message buffer)]
    Core <--> PB[(Peer buffer)]
    Core -->|Send| Host[Host transport]
    Host -->|handlers| Core
    Host <-->|network| Peers[Remote peers]
```

| Component        | Location                | Responsibility                                       |
|------------------|-------------------------|------------------------------------------------------|
| Protocol core    | `pkg/bmmc`              | Configuration, gossip rounds, handlers, public API   |
| Message buffer   | `pkg/internal/buffer`   | Message storage, digests, timestamp ordering         |
| Peer buffer      | `pkg/internal/peer`     | Known peers, random peer selection                   |
| Callback registry| `pkg/internal/callback` | Application callbacks and internal membership events |

The following design decisions affect applications directly:

- **Message identity.** The identifier of a message is the SHA-1 hash of its
  textual representation. Messages with the same textual representation are
  treated as one message.
- **Serialisation.** Protocol messages are encoded as JSON. Payloads received
  from a peer follow Go's generic JSON decoding rules; for example, an `int` is
  received as a `float64`, and a structure as a `map[string]any`.
- **Membership.** `AddPeer` and `RemovePeer` update the local view and create an
  internal message that is propagated by gossip. Internal messages occupy buffer
  space but are not returned by `GetMessages`.
- **Callback execution.** A callback runs on the node where the message is added
  and on each node that receives it. It may run more than once for a message, for
  instance when several peers supply it concurrently, and should be idempotent.

## 6. Usage

### 6.1 Installation

```bash
go get github.com/rstefan1/bimodal-multicast
```

```go
import "github.com/rstefan1/bimodal-multicast/pkg/bmmc"
```

### 6.2 Implementing the Transport

The host must implement the [`Peer`](pkg/internal/peer/peer.go) interface. `String`
returns the address of the node, and `Send` delivers a message to the given route
of a peer.

```go
type Peer interface {
	String() string
	Send(msg []byte, route string, peerToSend string) error
}
```

### 6.3 Configuration

```go
cfg := &bmmc.Config{
	Host:       host,
	BufferSize: 2048,
	Beta:       0.3,
	Callbacks: map[string]func(any, *slog.Logger) error{
		"my-callback": func(msg any, logger *slog.Logger) error {
			logger.Info("message synchronised", "msg", msg)

			return nil
		},
	},
	Logger:        slog.Default(),
	RoundDuration: 100 * time.Millisecond,
}
```

| Parameter       | Required | Default                    | Description                                                                                         |
|-----------------|----------|----------------------------|-----------------------------------------------------------------------------------------------------|
| `Host`          | Yes      | –                          | The local node, which implements the `Peer` interface.                                              |
| `BufferSize`    | Yes      | –                          | The capacity of the message buffer, internal messages included. |
| `Beta`          | No       | `0.3`                      | The fan-out factor $\beta$. It must be less than 1.                                                 |
| `Callbacks`     | No       | None                       | Functions indexed by callback type. The names `add-peer` and `remove-peer` are reserved.            |
| `Logger`        | No       | Text output, level `INFO`  | A [structured logger](https://pkg.go.dev/log/slog).                                                 |
| `RoundDuration` | No       | `100ms`                    | The pause between two consecutive gossip rounds.                                                    |

The first argument of a callback is the complete buffer element, which contains
the payload together with its metadata.

### 6.4 Connecting the Handlers

The host server must pass the body of each incoming request to the handler that
corresponds to its route.

| Route                       | Handler                               |
|-----------------------------|---------------------------------------|
| `bmmc.GossipRoute`          | `node.GossipHandler(body)`            |
| `bmmc.SolicitationRoute`    | `node.SolicitationHandler(body)`      |
| `bmmc.SynchronizationRoute` | `node.SynchronizationHandler(body)`   |

### 6.5 Running a Node

Once the host server is running, the protocol can be started and used as follows:

```go
node, err := bmmc.New(cfg)
if err != nil {
	return err
}

if err := node.Start(); err != nil {
	return err
}
defer node.Stop()

// Register a peer.
if err := node.AddPeer("localhost:19001"); err != nil {
	return err
}

// Disseminate messages, with and without a callback.
if err := node.AddMessage("a message", "my-callback"); err != nil {
	return err
}

if err := node.AddMessage(12345, bmmc.NOCALLBACK); err != nil {
	return err
}

// Inspect the local state.
fmt.Println(node.GetMessages(), node.GetPeers())
```

### 6.6 Complete Examples

- [HTTP transport](_examples/http)
- [Maelstrom node](_examples/maelstrom)

## 7. Functional Validation

The implementation is validated at three levels:

- **Unit tests** cover the message buffer, the peer buffer, the callback registry
  and the gossip rounds.
- **Integration tests** run groups of two and ten nodes over HTTP and check that
  all nodes obtain the same set of messages.
- **End-to-end tests** run the library under the *broadcast* workload of
  [Maelstrom](https://github.com/jepsen-io/maelstrom), a workbench for testing
  distributed systems on a simulated network.

```bash
make dependencies   # install the development tools
make test           # unit and integration tests, with the race detector enabled
make e2e-tests      # Maelstrom tests; requires Docker
```

## 8. Future Work

A natural extension of this work is the addition of the initial best-effort
multicast phase of the original protocol, which would complement the existing
gossip-based repair.

## References

<a id="ref-1"></a>[1] K. P. Birman, M. Hayden, O. Ozkasap, Z. Xiao, M. Budiu, and
Y. Minsky, "Bimodal multicast," *ACM Transactions on Computer Systems*, vol. 17,
no. 2, pp. 41–88, May 1999. doi:
[10.1145/312203.312207](https://doi.org/10.1145/312203.312207)

<a id="ref-2"></a>[2] A. Demers et al., "Epidemic algorithms for replicated
database maintenance," in *Proceedings of the Sixth Annual ACM Symposium on
Principles of Distributed Computing (PODC)*, Vancouver, Canada, Aug. 1987,
pp. 1–12.

<a id="ref-3"></a>[3] P. T. Eugster, R. Guerraoui, A.-M. Kermarrec, and
L. Massoulié, "Epidemic information dissemination in distributed systems,"
*Computer*, vol. 37, no. 5, pp. 60–67, May 2004. doi:
[10.1109/MC.2004.1297243](https://doi.org/10.1109/MC.2004.1297243)

## How to Cite

```bibtex
@software{stefan_bimodal_multicast,
  author  = {Stefan, Robert Andrei},
  title   = {Bimodal Multicast: A Transport-Agnostic Gossip Library in Go},
  version = {0.7.0},
  url     = {https://github.com/rstefan1/bimodal-multicast}
}
```

## Contributing

Contributions are welcome, whether as bug reports, feature requests or pull
requests. Please open an [issue](https://github.com/rstefan1/bimodal-multicast/issues)
to discuss substantial changes in advance.

## License

This project is distributed under the Apache License 2.0. See the
[LICENSE](LICENSE) file for the full text.
