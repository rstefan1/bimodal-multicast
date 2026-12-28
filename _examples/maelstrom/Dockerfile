FROM golang:1.27-bookworm

RUN mkdir -p bmmc-maelstrom/bin

RUN set -ex && \
    apt update && \
    apt install bzip2 && \
    apt install openjdk-17-jdk --yes && \
    apt install graphviz --yes && \
    apt install gnuplot --yes

RUN set -ex && \
    wget https://github.com/jepsen-io/maelstrom/releases/download/v0.2.4/maelstrom.tar.bz2 && \
    tar -xf maelstrom.tar.bz2 && \
    cp -r maelstrom/ bmmc-maelstrom/bin/

# use the library from the current working tree
COPY go.mod go.sum src/
COPY pkg src/pkg
COPY _examples/maelstrom/go.mod _examples/maelstrom/go.sum _examples/maelstrom/*.go src/_examples/maelstrom/

RUN cd src/_examples/maelstrom && go install .

ENTRYPOINT ./bmmc-maelstrom/bin/maelstrom/maelstrom test -w broadcast --bin $GOPATH/bin/bmmc-maelstrom --node-count 25 --time-limit 20 --rate 100 --latency 100
