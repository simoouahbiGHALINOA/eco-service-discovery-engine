# Architecture

## Scope

A Go starter for registering, resolving, and expiring service endpoints in memory. It is not a production discovery backend and does not perform network health checks.

## Design

The starter keeps its domain logic in a small library package and exposes a deterministic command-line example. Inputs and validation are explicit; no external services or credentials are required.

## Production considerations

Before adapting this prototype for production, define persistence, authentication, observability, operational limits, threat model, and integration tests for the target environment.
