# 3-Minute Presentation Outline

## 0:00–0:30 — Problem and goal

This project manages users, teams, folders, and notes with secure sharing. The goal is to show a practical Go backend that covers authentication, team management, asset permissions, concurrency, caching, events, and local deployment.

## 0:30–1:10 — Architecture

The system runs as one Go API service and one Go worker service. PostgreSQL is the source of truth. Redis caches team, asset, and access-control data. RabbitMQ decouples API writes from audit logging. Docker Compose runs everything locally.

## 1:10–1:50 — Key features demo

Show manager registration and login. Create a team, add a member, create a folder and note, then share the folder with read or write permission. Explain that note access is inherited from folder sharing. Show that managers can read team member assets but cannot edit unless explicitly shared.

## 1:50–2:20 — Concurrency and events

Demonstrate CSV user import. Explain that the endpoint parses rows and uses goroutines, channels, and a worker pool to create users concurrently. Then show RabbitMQ events and audit logs written by the worker.

## 2:20–3:00 — Future improvement pitch

The first major bottleneck would be access-control lookup at scale. As teams and assets grow, repeated joins across teams, shares, folders, and notes can become expensive. The future improvement is to create a dedicated authorization projection service. It would consume team and asset events, maintain a read-optimized permission table or cache, and let the API validate access with one fast lookup. This keeps the main database normalized while making authorization scalable.
