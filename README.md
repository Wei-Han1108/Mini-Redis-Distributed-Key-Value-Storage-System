# Final Project Proposal: Mini Redis — Distributed Key-Value Storage System

**Team Members:**  
- [Your Name]  
- [Partner’s Name]  

---

## 1. Subject and Goal
We propose to build **Mini Redis**, a simplified distributed key-value store inspired by Redis and Dynamo.  
Our goal is to demonstrate practical understanding of **replication, consistency, and fault tolerance** in distributed systems.

### Core Features
- **Consistent Hashing** for data partitioning and load balancing.  
- **Replication (N=3)** using a primary–replica model.  
- **Eventual Consistency** with Last-Write-Wins (LWW) and optional read-repair.  
- **Failure Detection** through periodic heartbeats and automatic leader re-election.  
- **Simple Networking Layer** (TCP or MPI) with a Redis-like API: `GET`, `SET`, `DEL`.  
- **Performance Evaluation** across 1→7 nodes to measure scalability and fault recovery.

---

## 2. Team Roles
| Member | Responsibilities |
|:--------|:-----------------|
| [Your Name] | System design, networking, consistent hashing, CLI tools. |
| [Partner’s Name] | Replication, consistency, leader election, performance testing. |

Both members will collaborate on documentation, integration, and final presentation.

---

## 3. Milestones and Timeline
| Week | Dates | Goals |
|:----:|:------|:------|
| **1** | Oct 30 – Nov 6 | Single-node KV store, TCP communication, consistent hashing. |
| **2** | Nov 7 – Nov 13 | Add replication and leader election, heartbeat-based membership. |
| **3** | Nov 14 – Nov 20 | Implement LWW consistency, read repair, fault-tolerance tests. |
| **4** | Nov 21 – Nov 28 | Run scalability benchmarks (1–7 nodes), collect performance data. |
| **5** | Nov 29 – Dec 5 | Polish documentation, prepare demo & presentation. |

---

## 4. Feasibility and Evaluation
The project is **ambitious but feasible** for two members.  
We will evaluate:
- **Correctness:** read/write consistency and replica recovery after failure.  
- **Performance:** throughput, latency, and scalability curves.  
- **Reliability:** failover and recovery time under simulated node crashes.  

Expected results: near-linear scaling (R² ≈ 0.98) and successful auto-recovery after node failure.

---

**Outcome:**  
A working distributed KV system demonstrating replication, consistency, and scalability — strong evidence of distributed systems and backend engineering skills.
