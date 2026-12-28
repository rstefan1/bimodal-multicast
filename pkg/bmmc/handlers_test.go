/*
Copyright 2019 Robert Andrei STEFAN

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package bmmc

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakeHost struct{}

func (fakeHost) String() string { return "fake-host" }

func (fakeHost) Send(_ []byte, _, _ string) error { return nil }

var _ = Describe("SynchronizationHandler", func() {
	// order contains the indexes of the changes: 0 is the newest one
	DescribeTable("keeps the newest change of a peer, regardless of the order of changes",
		func(order []int, expectedPeers []string) {
			src, err := New(&Config{Host: fakeHost{}, BufferSize: 8})
			Expect(err).ToNot(HaveOccurred())

			dst, err := New(&Config{Host: fakeHost{}, BufferSize: 8})
			Expect(err).ToNot(HaveOccurred())

			// alternate additions and removals
			for i := range order {
				if i%2 == 0 {
					Expect(src.AddPeer("peer")).To(Succeed())
				} else {
					Expect(src.RemovePeer("peer")).To(Succeed())
				}
			}

			changes := src.messageBuffer.ElementsFromIDs(src.messageBuffer.Digest())
			Expect(changes).To(HaveLen(len(order)))

			// each change arrives in its own message
			for _, i := range order {
				body, err := json.Marshal(Synchronization{Elements: changes[i : i+1]})
				Expect(err).ToNot(HaveOccurred())

				dst.SynchronizationHandler(body)
			}

			Expect(dst.GetPeers()).To(ConsistOf(expectedPeers))
		},
		Entry("add, remove", []int{1, 0}, []string{}),
		Entry("remove, late add", []int{0, 1}, []string{}),
		Entry("add, remove, re-add", []int{2, 1, 0}, []string{"peer"}),
		Entry("re-add, late remove, late add", []int{0, 1, 2}, []string{"peer"}),
		Entry("add, re-add, late remove", []int{2, 0, 1}, []string{"peer"}),
	)
})
