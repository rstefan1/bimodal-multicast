/*
Copyright 2024 Robert Andrei STEFAN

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

package buffer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Buffer interface", func() {
	Describe("NewElement function", func() {
		It("creates new element", func() {
			el, err := NewElement("message", "callback type", true)
			Expect(err).ToNot(HaveOccurred())

			Expect(el.ID).NotTo(BeEmpty())
			Expect(el.Timestamp).NotTo(BeNil())
			Expect(el.Msg).To(Equal("message"))
			Expect(el.CallbackType).To(Equal("callback type"))
			Expect(el.GossipCount).To(Equal(int64(0)))
			Expect(el.Internal).To(BeTrue())
		})

		DescribeTable("creates different IDs for different messages",
			func(msg1, msg2 any) {
				el1, err := NewElement(msg1, "callback type", false)
				Expect(err).ToNot(HaveOccurred())

				sameEl1, err := NewElement(msg1, "callback type", false)
				Expect(err).ToNot(HaveOccurred())

				el2, err := NewElement(msg2, "callback type", false)
				Expect(err).ToNot(HaveOccurred())

				Expect(sameEl1.ID).To(Equal(el1.ID))
				Expect(el2.ID).ToNot(Equal(el1.ID))
			},
			Entry("different values", "1", "2"),
			Entry("different types", 1, "1"),
			Entry("different types of nested values", []any{1}, []any{"1"}),
		)
	})
})
