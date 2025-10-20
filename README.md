# 🔥 Fighting Forest Fires Simulation — Decentralized Trucks

Simulate firetrucks battling forest fires on a **20×20 grid** in Go. Trucks communicate **directly with each other** using NATS to coordinate water usage and fight fires autonomously, without a single central pump.

---

## ⚙️ Features (Current Version)

### Grid & Fires
- 20×20 cells  
- Fires can **ignite randomly** and **grow** if unattended  
- Fire spreads only if no truck is nearby  

### Firetrucks
- Start at **grid center**  
- Move randomly until they detect a fire  
- Stop moving on fire and attempt extinguishing  

### Water Supply
- Each truck **requests water** before extinguishing  
- **Mutual exclusion** ensures only one truck uses water per location at a time  
- **Lamport timestamps** enforce fairness in water access  

### Decentralized NATS Communication
- Trucks subscribe to `fire_updates` to detect fires  
- Trucks send water requests via `truck_requests` and reply via `truck_replies`  
- Each truck grants or defers water requests based on Lamport clock  
- Optional central pump can still be used  

### Console Output
- `.` → empty  
- `🔥` → fire  
- `🚒` → truck  
- `🧯` → truck on fire  
- `[TruckX] 📨 Sent water request (L=…)` → water request sent  
- `[TruckX] 💧 Entering critical section` → truck is using water  
- `[TruckX] 💧 Released water` → truck finished  

---

## 📂 Project Structure

fighting_fire_communication/        
├─ main.go # Simulation entry point       
├─ grid/                              
│ ├─ grid.go # Grid, cells, fire logic            
│ ├─ firetruck.go # Truck movement & extinguishing           
│ ├─ water.go # Shared water supply per timestep                
│ ├─ simulation.go # Simulation loop                  
├─ network/                       
│ ├─ lamport.go # Lamport clock           
│ ├─ fire_update.go # Fire update struct                         
│ ├─ fire_update_publisher.go # Publishes fire events to trucks                  
│ ├─ truck.go # Decentralized truck client logic                  
│ ├─ pump.go # Optional centralized pump                      

yaml
Copy code

---

## 🏃‍♂️ Running the Project

### 1️⃣ Start NATS Server (Docker)

```bash
docker run -p 4222:4222 nats:latest
This will start NATS on port 4222.

2️⃣ Start Pump (Optional)
bash
Copy code
go run . pump
Starts the centralized NATS pump server (for backward compatibility or testing).

3️⃣ Run Truck Clients (Decentralized)
bash
Copy code
go run . truck
Starts 8 trucks in decentralized mode

Trucks coordinate water access using Lamport clocks and Ricart-Agrawala mutual exclusion

Fires are automatically extinguished once trucks enter critical section

4️⃣ Run Simulation Locally
bash
Copy code
go run .
Fires spawn and grow over time

Trucks move randomly and fight fires

Console shows grid state, truck logs, and fire updates

⏱️ Simulation Example
Copy code
.  .  .  .  .  .  .  .  .  .
.  .  🔥 .  .  .  .  .  .  .
.  .  🚒 .  .  .  .  .  .  .
.  .  .  .  .  .  .  .  .  .
🔥 = fire

🚒 = truck

Trucks automatically request and use water in decentralized coordination

Example truck log:

scss
Copy code
[Truck1] 📨 Sent water request (L=3)
[Truck2] 📨 Sent water request (L=4)
[Truck1] 💧 Entering critical section (water granted)
[Truck1] 💧 Released water
🚀 Key Algorithms
Decentralized Mutual Exclusion (Ricart-Agrawala)
Trucks request permission to use water from all other trucks

Use Lamport timestamps to determine request order

Only grant water to the truck with earliest timestamp

Fire Spread
Fires grow if no truck is nearby

Randomly ignite new fires each step

⚠️ Notes
Simulation speed is adjustable via Simulation.Delay in main.go

Trucks log every water request and usage

Pump is optional; decentralized trucks can operate without it

**### Add Robustness to Handle Truck Failures and Delays **

Robustness: Water access requests now include a timeout mechanism (3 seconds) to handle failed or delayed peer trucks.
Dynamic Discovery: Trucks register on startup to maintain a dynamic list of active peers, ensuring accurate coordination even if trucks fail or join late.
