package api

// Use case scenario numbers for AvailableScenariosForEntity and IsScenarioAvailableAtEntity.
//
// The numbers follow the scenario tables of the use case implementations.
// The same number means different things in different use cases.

// MGCP - Monitoring of Grid Connection Point
const (
	MGCPPowerLimitationFactor uint = 1 // PV feed-in power limitation factor
	MGCPPower                 uint = 2 // momentary total power
	MGCPEnergyFeedIn          uint = 3 // total feed-in energy
	MGCPEnergyConsumed        uint = 4 // total consumed energy
	MGCPCurrentPerPhase       uint = 5 // momentary current per phase
	MGCPVoltagePerPhase       uint = 6 // voltage per phase
	MGCPFrequency             uint = 7 // frequency
)

// MPC - Monitoring of Power Consumption
const (
	MPCPower           uint = 1 // momentary power, total and per phase
	MPCEnergyConsumed  uint = 2 // total consumed energy
	MPCCurrentPerPhase uint = 3 // momentary current per phase
	MPCVoltagePerPhase uint = 4 // voltage per phase
	MPCFrequency       uint = 5 // frequency
)

// MDT - Monitoring of DHW Temperature
const (
	MDTTemperature uint = 1 // domestic hot water temperature
)

// LPC - Limitation of Power Consumption, same for the CS and EG actors
const (
	LPCLimit      uint = 1 // active power consumption limit
	LPCFailsafe   uint = 2 // failsafe limit and duration
	LPCHeartbeat  uint = 3 // heartbeat
	LPCNominalMax uint = 4 // nominal maximum power consumption
)

// LPP - Limitation of Power Production, same for the CS and EG actors
const (
	LPPLimit      uint = 1 // active power production limit
	LPPFailsafe   uint = 2 // failsafe limit and duration
	LPPHeartbeat  uint = 3 // heartbeat
	LPPNominalMax uint = 4 // nominal maximum power production
)

// OPEV - Overload Protection by EV Charging Current Curtailment
const (
	OPEVLimit          uint = 1 // obligation current limits
	OPEVHeartbeat      uint = 2 // heartbeat
	OPEVOperatingState uint = 3 // operating state of the CEM
)

// OSCEV - Optimization of Self-Consumption during EV Charging
const (
	OSCEVLimit          uint = 1 // recommendation current limits
	OSCEVHeartbeat      uint = 2 // heartbeat
	OSCEVOperatingState uint = 3 // operating state of the CEM
)

// EVCEM - EV Charging Electricity Measurement
const (
	EVCEMCurrent uint = 1 // current per phase
	EVCEMPower   uint = 2 // power per phase
	EVCEMEnergy  uint = 3 // charged energy
)

// EVSOC - EV State Of Charge
const (
	EVSOCStateOfCharge uint = 1 // state of charge
)
