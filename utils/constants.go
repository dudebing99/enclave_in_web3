package utils

// MaxPrivateKeys limits the number of keys held in memory by one keeper.
// Large exchanges can run multiple enclave instances and route by instance id.
const MaxPrivateKeys uint32 = 1000000
