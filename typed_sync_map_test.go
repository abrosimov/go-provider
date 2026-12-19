package provider_test

import (
	"fmt"
	"sync"

	"github.com/abrosimov/go-provider"
)

type stringerStub struct {
	text string
}

func (s stringerStub) String() string {
	return s.text
}

func (s *ProviderTestSuite) TestTypedSyncMapLoad() {
	s.Run("missing key in empty map returns zero value and false", func() {
		var m provider.TypedSyncMapForTest[string, int]

		got, ok := m.Load("absent")

		s.Require().False(ok)
		s.Require().Equal(0, got)
	})

	s.Run("missing key returns zero value of a pointer type", func() {
		var m provider.TypedSyncMapForTest[string, *stringerStub]

		got, ok := m.Load("absent")

		s.Require().False(ok)
		s.Require().Nil(got)
	})

	s.Run("stored zero value is reported as present", func() {
		var m provider.TypedSyncMapForTest[string, int]
		_, loaded := m.LoadOrStore("zero", 0)
		s.Require().False(loaded)

		got, ok := m.Load("zero")

		s.Require().True(ok)
		s.Require().Equal(0, got)
	})

	s.Run("keys are distinguished by value", func() {
		var m provider.TypedSyncMapForTest[string, int]
		m.LoadOrStore("a", 1)
		m.LoadOrStore("b", 2)

		a, okA := m.Load("a")
		b, okB := m.Load("b")

		s.Require().True(okA)
		s.Require().True(okB)
		s.Require().Equal(1, a)
		s.Require().Equal(2, b)
	})
}

func (s *ProviderTestSuite) TestTypedSyncMapInterfaceValues() {
	s.Run("Load reports a stored nil interface as present without panicking", func() {
		var m provider.TypedSyncMapForTest[string, fmt.Stringer]
		_, loaded := m.LoadOrStore("nil", nil)
		s.Require().False(loaded)

		s.Require().NotPanics(func() {
			got, ok := m.Load("nil")

			s.Require().True(ok)
			s.Require().Nil(got)
		})
	})

	s.Run("Load keeps the dynamic type of a stored interface value", func() {
		var m provider.TypedSyncMapForTest[string, fmt.Stringer]
		want := stringerStub{text: "hello"}
		m.LoadOrStore("k", want)

		got, ok := m.Load("k")

		s.Require().True(ok)
		s.Require().Equal(want, got)
	})

	s.Run("LoadOrStore returns a stored nil interface as nil and does not replace it", func() {
		var m provider.TypedSyncMapForTest[string, fmt.Stringer]
		m.LoadOrStore("k", nil)

		s.Require().NotPanics(func() {
			actual, loaded := m.LoadOrStore("k", stringerStub{text: "late"})

			s.Require().True(loaded)
			s.Require().Nil(actual)
		})
		got, ok := m.Load("k")
		s.Require().True(ok)
		s.Require().Nil(got)
	})
}

func (s *ProviderTestSuite) TestTypedSyncMapRangeNilInterface() {
	var m provider.TypedSyncMapForTest[string, fmt.Stringer]
	m.LoadOrStore("nil", nil)

	visited := 0
	s.Require().NotPanics(func() {
		m.Range(func(k string, v fmt.Stringer) bool {
			visited++
			s.Require().Equal("nil", k)
			s.Require().Nil(v)
			return true
		})
	})

	s.Require().Equal(1, visited)
}

func (s *ProviderTestSuite) TestTypedSyncMapLoadOrStore() {
	s.Run("new key stores and returns the given value", func() {
		var m provider.TypedSyncMapForTest[string, int]

		actual, loaded := m.LoadOrStore("new", 7)

		s.Require().False(loaded)
		s.Require().Equal(7, actual)
		got, ok := m.Load("new")
		s.Require().True(ok)
		s.Require().Equal(7, got)
	})

	s.Run("stored key returns the first value and keeps it", func() {
		var m provider.TypedSyncMapForTest[string, int]
		m.LoadOrStore("k", 100)

		actual, loaded := m.LoadOrStore("k", 200)

		s.Require().True(loaded)
		s.Require().Equal(100, actual)
		got, _ := m.Load("k")
		s.Require().Equal(100, got)
	})
}

func (s *ProviderTestSuite) TestTypedSyncMapRange() {
	s.Run("empty map never calls the callback", func() {
		var m provider.TypedSyncMapForTest[string, int]
		calls := 0

		m.Range(func(string, int) bool {
			calls++
			return true
		})

		s.Require().Zero(calls)
	})

	s.Run("visits every entry with typed keys and values", func() {
		var m provider.TypedSyncMapForTest[string, int]
		want := map[string]int{"one": 1, "two": 2, "three": 3}
		for k, v := range want {
			m.LoadOrStore(k, v)
		}

		got := make(map[string]int)
		m.Range(func(k string, v int) bool {
			got[k] = v
			return true
		})

		s.Require().Equal(want, got)
	})

	s.Run("callback returning false on the second entry stops after two", func() {
		var m provider.TypedSyncMapForTest[string, int]
		for _, k := range []string{"a", "b", "c"} {
			m.LoadOrStore(k, 1)
		}

		calls := 0
		m.Range(func(string, int) bool {
			calls++
			return calls < 2
		})

		s.Require().Equal(2, calls)
	})
}

func (s *ProviderTestSuite) TestTypedSyncMapClear() {
	s.Run("removes every entry from Range and Load", func() {
		var m provider.TypedSyncMapForTest[string, int]
		for _, k := range []string{"a", "b", "c"} {
			m.LoadOrStore(k, 1)
		}

		m.Clear()

		calls := 0
		m.Range(func(string, int) bool {
			calls++
			return true
		})
		s.Require().Zero(calls)
		got, ok := m.Load("a")
		s.Require().False(ok)
		s.Require().Equal(0, got)
	})

	s.Run("map is usable again and a cleared key can be stored anew", func() {
		var m provider.TypedSyncMapForTest[string, int]
		m.LoadOrStore("k", 1)
		m.Clear()

		actual, loaded := m.LoadOrStore("k", 2)

		s.Require().False(loaded)
		s.Require().Equal(2, actual)
	})

	s.Run("clearing an empty map is a no-op", func() {
		var m provider.TypedSyncMapForTest[string, int]

		s.Require().NotPanics(m.Clear)
	})
}

func (s *ProviderTestSuite) TestTypedSyncMapConcurrentLoadOrStore() {
	const goroutines = 64

	var (
		m       provider.TypedSyncMapForTest[string, int]
		wg      sync.WaitGroup
		actuals [goroutines]int
		loadeds [goroutines]bool
	)
	wg.Add(goroutines)
	for i := range goroutines {
		go func() {
			defer wg.Done()
			actuals[i], loadeds[i] = m.LoadOrStore("shared", i+1)
		}()
	}
	wg.Wait()

	stored, ok := m.Load("shared")
	s.Require().True(ok)
	winners := 0
	for i := range goroutines {
		s.Require().Equal(stored, actuals[i])
		if !loadeds[i] {
			winners++
			s.Require().Equal(i+1, stored)
		}
	}
	s.Require().Equal(1, winners)
}

func (s *ProviderTestSuite) TestTypedSyncMapConcurrentMixedAccess() {
	const (
		goroutines = 50
		operations = 100
	)

	var (
		m          provider.TypedSyncMapForTest[int, int]
		wg         sync.WaitGroup
		mismatches [goroutines]int
	)
	wg.Add(goroutines)
	for i := range goroutines {
		go func() {
			defer wg.Done()
			for j := range operations {
				key := i*operations + j
				m.LoadOrStore(key, key*2)
				if got, ok := m.Load(key); ok && got != key*2 {
					mismatches[i]++
				}
				if j%25 == 0 {
					m.Range(func(int, int) bool { return true })
				}
			}
		}()
	}
	wg.Wait()

	for i := range goroutines {
		s.Require().Zero(mismatches[i])
	}
	count := 0
	m.Range(func(k, v int) bool {
		count++
		s.Require().Equal(k*2, v)
		return true
	})
	s.Require().Equal(goroutines*operations, count)
}
