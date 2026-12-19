module bmmc-maelstrom

go 1.27.5

require (
	github.com/jepsen-io/maelstrom/demo/go v0.0.0-20231231190402-2674df7c1076
	github.com/rstefan1/bimodal-multicast v0.0.0
)

replace github.com/rstefan1/bimodal-multicast v0.0.0 => ../../
