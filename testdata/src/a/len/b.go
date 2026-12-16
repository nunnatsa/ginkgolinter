package len

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("", func() {
	It("", func() {
		s := []int{1, 2, 3, 4}
		Expect(len(s) == 4).Should(Equal(true))               // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s\)\.Should\(HaveLen\(4\)\). instead`
		Expect(4 == len(s)).Should(Equal(true))               // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s\)\.Should\(HaveLen\(4\)\). instead`
		Expect(len(s) == 4).WithOffset(1).Should(Equal(true)) // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s\)\.WithOffset\(1\)\.Should\(HaveLen\(4\)\). instead`
		Expect(4 == len(s)).WithOffset(1).Should(Equal(true)) // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s\)\.WithOffset\(1\)\.Should\(HaveLen\(4\)\). instead`
		s2 := make([]int, 4)
		copy(s2, s)
		Expect(len(s2) == len(s)).Should(Equal(true)) // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s2\)\.Should\(HaveLen\(len\(s\)\)\). instead`
		Expect(len(s) == 4).Should(Not(BeFalse()))    // want `ginkgo-linter: wrong length assertion\. Consider using .Expect\(s\)\.Should\(HaveLen\(4\)\). instead`
	})

	It("non equal comparisons", func() {
		s := []int{1, 2, 3, 4}
		Expect(len(s) > 0).Should(BeTrue())      // want `Expect\(s\)\.ShouldNot\(BeEmpty\(\)\)`
		Expect(len(s) > 0).Should(Equal(true))   // want `Expect\(s\)\.ShouldNot\(BeEmpty\(\)\)`
		Expect(len(s) > 0).ShouldNot(BeFalse())  // want `Expect\(s\)\.ShouldNot\(BeEmpty\(\)\)`
		Expect(len(s) >= 1).Should(BeTrue())     // want `Expect\(s\)\.ShouldNot\(BeEmpty\(\)\)`
		Expect(len(s) >= 1).ShouldNot(BeFalse()) // want `Expect\(s\)\.ShouldNot\(BeEmpty\(\)\)`
		Expect(len(s) >= 4).Should(BeTrue())     // want `Expect\(s\)\.Should\(HaveLen\(BeNumerically\(">=", 4\)\)\)`
		Expect(len(s) > 3).Should(BeTrue())      // want `Expect\(s\)\.Should\(HaveLen\(BeNumerically\(">", 3\)\)\)`
		Expect(len(s) < 5).Should(BeTrue())      // want `Expect\(s\)\.Should\(HaveLen\(BeNumerically\("<", 5\)\)\)`
		Expect(len(s) < 3).Should(BeFalse())     // want `Expect\(s\)\.ShouldNot\(HaveLen\(BeNumerically\("<", 3\)\)\)`
		Expect(len(s) < 3).Should(Not(BeTrue())) // want `Expect\(s\)\.ShouldNot\(HaveLen\(BeNumerically\("<", 3\)\)\)`
		Expect(len(s) <= 4).Should(Equal(true))  // want `Expect\(s\)\.Should\(HaveLen\(BeNumerically\("<=", 4\)\)\)`
	})
})
