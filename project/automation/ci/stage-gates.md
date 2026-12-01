# Stage Gates

Every pushed stage passes formatting, diff checks, English comment checks,
vet, documentation generation, site generation, and the full test suite.
A stage that only changes documentation still runs the full Go test suite.
