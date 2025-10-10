# 🔥 Fighting Forest Fires Simulation Comminucation

Simulate firetrucks battling forest fires on a **20×20 grid** in Go. Trucks communicate with a **central pump** via TCP to request water and fight fires autonomously.

---

## ⚙️ Features (Current Version)

* **Grid & Fires**

  * 20×20 cells              
  * Fires can **ignite** and **grow** if unattended          
  * Fire spreads only if no truck nearby         
* **Firetrucks**         

  * Start at **grid center**             
  * Move randomly until they find a fire        
  * Stop moving when on fire and extinguish it       
* **Water Supply**          

  * Shared per timestep            
  * Trucks request water from pump             
  * Only available water granted; resets each step         
* **TCP Communication**          

  * Pump acknowledges water requests            
  * Trucks report actions automatically          
* **Console Output**       

  * `.` → empty         
  * `🔥` → fire           
  * `🚒` → truck            
  * `🧯` → truck on fire        

---

## 📂 Project Structure

```
fighting_fire_communication/       
├─ main.go             # Simulation entry point         
├─ grid/      
│  ├─ grid.go          # Grid, cells, fire logic       
│  ├─ firetruck.go     # Truck movement & extinguishing      
│  ├─ water.go         # Shared water supply       
│  ├─ simulation.go    # Simulation loop       
├─ network/           
│  ├─ pump.go          # TCP pump server           
│  ├─ truck.go         # TCP truck client              
```

---

## 🏃‍♂️ Running the Project

### 1️⃣ Start Pump

```bash
go run . pump
```

Starts the **TCP pump server** for trucks to connect.

### 2️⃣ Run Truck Clients (Optional)

```bash
go run . truck
```

Sends messages to the pump manually (for testing).

### 3️⃣ Run Simulation

```bash
go run .
```

* Fires spawn and grow over time
* Trucks move randomly and fight fires
* Console shows **grid state** and pump messages

---

## ⏱ Simulation Example

```
. . . . . . . . . . 
. . . . F . . . . . 
. . . 🚒 . . . . . 
. . . . . . . . . . 
```

* `F` = fire
* `🚒` = truck
* Trucks stop on fire and report water usage to pump

---

## 🚀 Next Steps

* Implement **NATS messaging** for distributed communication
* Add **Lamport timestamps** to ensure fair water distribution
* Design **truck coordination strategies**

---

## ⚠️ Notes

* Current trucks **move randomly**; no naming or advanced strategy yet
* Simulation speed is adjustable via `Simulation.Delay` in `main.go`


