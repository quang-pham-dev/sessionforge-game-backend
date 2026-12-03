# Changelog

All notable changes to SessionForge are documented here.

## [Unreleased]

- Added reproducible multiplayer performance and failure baselines.
- Added versioned GameMode metadata, registry, replay hashing, and an example
  mode.
- Added production reference deployment documentation and release automation.

## Release process

Releases use semantic version tags in the form `vMAJOR.MINOR.PATCH`. Update
this file before creating a tag, run the full verification workflow, and push
the tag. The release workflow publishes immutable versioned images to GHCR,
adds provenance/SBOM attestations, and creates GitHub release notes.
