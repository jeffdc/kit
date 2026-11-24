---
title: 'Add omp/: the OMP safety guard hook, its tests and an installer'
stage: dropped
area: omp/**
created: "2026-11-24T20:03:11Z"
updated: "2026-11-24T20:06:56Z"
---

Ports the Claude Code deny/ask lists and CLAUDE.md git rules to an OMP tool_call hook, installed at ~/.omp/agent/hooks/pre/guards.ts. Part of moving off Claude Code.

Dropped: Jeff asked to stop using mull for this; the work is on the plain git branch omp-guard-hook instead
