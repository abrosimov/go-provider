package provider_test

import (
	"github.com/abrosimov/go-provider"
)

type registryProbe struct {
	name string
}

func provideRegistryProbe() error {
	return provider.Provide(func() (*registryProbe, error) {
		return &registryProbe{name: "probe"}, nil
	})
}

func provideRegistryProbeMultiValue() error {
	return provider.ProvideMultiValue(provider.NewDefaultValueCreator("n", func() (*registryProbe, error) {
		return &registryProbe{name: "n"}, nil
	}))
}

func (s *ProviderTestSuite) TestResetRegistry() {
	s.Run("fresh registry holds no providers", func() {
		s.Require().Empty(provider.GetProvidedTypes())
	})

	s.Run("reset drops providers so the same type can be provided again", func() {
		s.Require().NoError(provider.ResetRegistry())
		s.Require().NoError(provideRegistryProbe())
		s.Require().ErrorIs(provideRegistryProbe(), provider.ErrProviderAlreadyExists)
		s.Require().Len(provider.GetProvidedTypes(), 1)

		s.Require().NoError(provider.ResetRegistry())

		s.Require().Empty(provider.GetProvidedTypes())
		s.Require().NoError(provideRegistryProbe())
		s.Require().ErrorIs(provideRegistryProbe(), provider.ErrProviderAlreadyExists)
	})

	s.Run("reset forgets the registered kind so a type can switch to multi-value", func() {
		s.Require().NoError(provider.ResetRegistry())
		s.Require().NoError(provideRegistryProbe())
		s.Require().ErrorIs(provideRegistryProbeMultiValue(), provider.ErrTypeIsAlreadyProvided)

		s.Require().NoError(provider.ResetRegistry())

		s.Require().NoError(provideRegistryProbeMultiValue())
	})

	s.Run("reset on an already empty registry succeeds repeatedly", func() {
		s.Require().NoError(provider.ResetRegistry())
		s.Require().NoError(provider.ResetRegistry())
		s.Require().Empty(provider.GetProvidedTypes())
	})
}
