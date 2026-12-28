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
	It("keeps the newest change of a peer, regardless of the order of changes", func() {
		src, err := New(&Config{Host: fakeHost{}, BufferSize: 8})
		Expect(err).ToNot(HaveOccurred())

		dst, err := New(&Config{Host: fakeHost{}, BufferSize: 8})
		Expect(err).ToNot(HaveOccurred())

		syncPeers := func() []string {
			body, err := json.Marshal(Synchronization{Elements: src.messageBuffer.ElementsFromIDs(src.messageBuffer.Digest())})
			Expect(err).ToNot(HaveOccurred())

			dst.SynchronizationHandler(body)

			return dst.GetPeers()
		}

		Expect(src.AddPeer("peer")).To(Succeed())
		Expect(src.RemovePeer("peer")).To(Succeed())
		Expect(syncPeers()).To(BeEmpty())

		Expect(src.AddPeer("peer")).To(Succeed())
		Expect(syncPeers()).To(ConsistOf("peer"))
	})
})
