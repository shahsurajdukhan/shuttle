# 🚖 Shuttle

> A production-grade, scalable ride-booking backend built with Go.

Shuttle is an Uber/Ola-inspired ride-booking platform built from scratch using **Go**. The project is designed to simulate how a real-world ride-hailing backend is architected, developed, tested, deployed, and monitored.

The goal of Shuttle is not just to build a working application, but to explore **production-grade backend engineering, distributed systems, concurrency, real-time communication, database design, system architecture, and DevOps practices**.

---

## 🚀 Project Status

> 🟡 **Under Active Development**

Shuttle is being built incrementally, starting with the core backend infrastructure and gradually evolving into a distributed, production-ready ride-booking platform.

### Current Progress

- [x] Project initialization
- [x] Git & GitHub setup
- [x] Go module setup
- [x] HTTP server
- [x] Application bootstrap
- [x] Configuration management
- [x] Environment variables
- [x] Structured logging
- [x] Gin HTTP framework
- [x] API versioning
- [x] Health check API
- [x] Graceful server shutdown
- [ ] PostgreSQL
- [ ] Database migrations
- [ ] Authentication
- [ ] Rider management
- [ ] Driver management
- [ ] Ride management
- [ ] Driver matching
- [ ] Payments
- [ ] Real-time location tracking
- [ ] Redis
- [ ] RabbitMQ
- [ ] WebSockets
- [ ] Background workers
- [ ] Rate limiting
- [ ] Testing
- [ ] Docker
- [ ] CI/CD
- [ ] Monitoring
- [ ] Cloud deployment

---

# 🎯 Vision

The final goal is to build a backend capable of handling the complete lifecycle of a ride:

```text
Rider
  │
  │ Request Ride
  ▼
Shuttle API
  │
  ▼
Find Nearby Drivers
  │
  ▼
Driver Accepts Ride
  │
  ▼
Ride Starts
  │
  ├── Real-time Location
  ├── ETA Updates
  └── Ride Status
  │
  ▼
Ride Ends
  │
  ▼
Payment
  │
  ▼
Rating & Review
