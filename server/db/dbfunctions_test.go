package db

import "testing"

func setupTransferTestDB(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("CONFIG", dir)
	t.Setenv("DATA", dir)
	if _, err := Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := DB.DB(); err == nil {
			sqlDB.Close()
		}
	})
	Migrate()
}

// A share removed between the caller's check and this call (e.g. by a
// concurrent unshare) must not leave the vehicle without an owner: the whole
// transfer rolls back instead of only promoting half of it.
func TestTransferVehicleIsAtomic(t *testing.T) {
	setupTransferTestDB(t)
	const vehicleId, ownerId, newUserID = "v1", "owner", "newOwner"

	if err := DB.Create(&UserVehicle{UserID: ownerId, VehicleID: vehicleId, IsOwner: true}).Error; err != nil {
		t.Fatal(err)
	}

	// newUserID has no share at all: there is no row to promote.
	if err := TransferVehicle(vehicleId, ownerId, newUserID); err == nil {
		t.Fatal("expected an error, got none")
	}
	var owner UserVehicle
	if err := DB.Where("vehicle_id = ? AND user_id = ?", vehicleId, ownerId).First(&owner).Error; err != nil || !owner.IsOwner {
		t.Errorf("owner = %+v, %v; want IsOwner still true", owner, err)
	}
	if ok, err := IsVehicleOwner(vehicleId, newUserID); err != nil || ok {
		t.Errorf("new user owns the vehicle: %v, %v; want false", ok, err)
	}

	// Once newUserID is actually shared, the transfer succeeds normally.
	if err := DB.Create(&UserVehicle{UserID: newUserID, VehicleID: vehicleId, IsOwner: false}).Error; err != nil {
		t.Fatal(err)
	}
	if err := TransferVehicle(vehicleId, ownerId, newUserID); err != nil {
		t.Fatalf("TransferVehicle: %v", err)
	}
	if ok, err := IsVehicleOwner(vehicleId, newUserID); err != nil || !ok {
		t.Errorf("new owner = %v, %v; want true", ok, err)
	}
	if ok, err := IsVehicleOwner(vehicleId, ownerId); err != nil || ok {
		t.Errorf("old owner still owns the vehicle: %v, %v; want false", ok, err)
	}
}
