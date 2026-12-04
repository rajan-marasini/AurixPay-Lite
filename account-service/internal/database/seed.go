package database

import (
	"errors"
	"log/slog"
	"os"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/utils"
	"gorm.io/gorm"
)

type seedUserSpec struct {
	FullName      string
	Email         string
	Password      string
	Role          models.Role
	AccountNumber string
	InitialBal    float64
}

// Seed populates development/demo users, accounts, beneficiaries, and transactions idempotently.
func Seed(db *gorm.DB) {
	err := db.Transaction(func(tx *gorm.DB) error {
		staff, _, err := ensureUser(tx, seedUserSpec{
			FullName: "Aurix Staff Reviewer",
			Email:    "staff@aurixpay.com",
			Password: "Staff@123",
			Role:     models.RoleStaff,
		})
		if err != nil {
			return err
		}

		alice, _, err := ensureUser(tx, seedUserSpec{
			FullName: "Alice Johnson",
			Email:    "alice@aurixpay.com",
			Password: "Customer@123",
			Role:     models.RoleCustomer,
		})
		if err != nil {
			return err
		}

		aliceAcc, aliceCreated, err := ensureAccount(tx, alice.ID, "AXP100000001", 5000.00)
		if err != nil {
			return err
		}
		if aliceCreated {
			if err := seedAliceData(tx, alice.ID, aliceAcc.ID, staff.ID); err != nil {
				return err
			}
		}

		bob, _, err := ensureUser(tx, seedUserSpec{
			FullName: "Bob Martinez",
			Email:    "bob@aurixpay.com",
			Password: "Customer@123",
			Role:     models.RoleCustomer,
		})
		if err != nil {
			return err
		}

		bobAcc, bobCreated, err := ensureAccount(tx, bob.ID, "AXP100000002", 2500.00)
		if err != nil {
			return err
		}
		if bobCreated {
			if err := seedBobData(tx, bob.ID, bobAcc.ID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		slog.Error("Failed to seed database", "error", err.Error())
		os.Exit(1)
	}

	slog.Info("Database seeding completed")
}

func ensureUser(tx *gorm.DB, spec seedUserSpec) (*models.User, bool, error) {
	var existing models.User
	err := tx.Where("email = ?", spec.Email).First(&existing).Error
	if err == nil {
		return &existing, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
	}

	hash, err := utils.HashPassword(spec.Password)
	if err != nil {
		return nil, false, err
	}

	user := &models.User{
		FullName:     spec.FullName,
		Email:        spec.Email,
		PasswordHash: hash,
		Role:         spec.Role,
		IsActive:     true,
	}
	if err := tx.Create(user).Error; err != nil {
		return nil, false, err
	}
	return user, true, nil
}

func ensureAccount(tx *gorm.DB, userID, accountNumber string, initialBalance float64) (*models.Account, bool, error) {
	var existing models.Account
	err := tx.Where("user_id = ?", userID).First(&existing).Error
	if err == nil {
		return &existing, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
	}

	account := &models.Account{
		UserID:        userID,
		AccountNumber: accountNumber,
		Balance:       initialBalance,
		Currency:      "USD",
	}
	if err := tx.Create(account).Error; err != nil {
		return nil, false, err
	}
	return account, true, nil
}

func seedAliceData(tx *gorm.DB, userID, accountID, staffID string) error {
	beneficiaries := []models.Beneficiary{
		{
			UserID:        userID,
			Name:          "Bob Martinez",
			AccountNumber: "AXP100000002",
			BankName:      "Aurix Bank",
		},
		{
			UserID:        userID,
			Name:          "Apex Utilities",
			AccountNumber: "EXT99887766",
			BankName:      "Metro Commercial Bank",
		},
		{
			UserID:        userID,
			Name:          "Clara Chen",
			AccountNumber: "EXT44556677",
			BankName:      "First Horizon Bank",
		},
	}
	if err := tx.Create(&beneficiaries).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	reviewedAt := now.Add(-12 * time.Hour)

	transactions := []models.Transaction{
		{
			ReferenceNumber:          "AXP-20261201-0001",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[0].ID,
			BeneficiaryName:          beneficiaries[0].Name,
			BeneficiaryAccountNumber: beneficiaries[0].AccountNumber,
			Amount:                   250.00,
			Currency:                 "USD",
			Description:              "Shared dinner split",
			Status:                   models.TransactionStatusApproved,
			ReviewedBy:               &staffID,
			ReviewedAt:               &reviewedAt,
			CreatedAt:                now.Add(-96 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261201-0002",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[1].ID,
			BeneficiaryName:          beneficiaries[1].Name,
			BeneficiaryAccountNumber: beneficiaries[1].AccountNumber,
			Amount:                   120.50,
			Currency:                 "USD",
			Description:              "Monthly electricity bill",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-72 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261202-0003",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[2].ID,
			BeneficiaryName:          beneficiaries[2].Name,
			BeneficiaryAccountNumber: beneficiaries[2].AccountNumber,
			Amount:                   1450.00,
			Currency:                 "USD",
			Description:              "Freelance design milestone",
			Status:                   models.TransactionStatusFlagged,
			ReviewedBy:               &staffID,
			ReviewedAt:               &reviewedAt,
			CreatedAt:                now.Add(-48 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261203-0004",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[0].ID,
			BeneficiaryName:          beneficiaries[0].Name,
			BeneficiaryAccountNumber: beneficiaries[0].AccountNumber,
			Amount:                   75.25,
			Currency:                 "USD",
			Description:              "Groceries reimbursement",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-24 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261203-0005",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[1].ID,
			BeneficiaryName:          beneficiaries[1].Name,
			BeneficiaryAccountNumber: beneficiaries[1].AccountNumber,
			Amount:                   64.00,
			Currency:                 "USD",
			Description:              "Internet subscription",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-6 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261204-0006",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[2].ID,
			BeneficiaryName:          beneficiaries[2].Name,
			BeneficiaryAccountNumber: beneficiaries[2].AccountNumber,
			Amount:                   320.00,
			Currency:                 "USD",
			Description:              "Equipment deposit",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-1 * time.Hour),
		},
	}

	return tx.Create(&transactions).Error
}

func seedBobData(tx *gorm.DB, userID, accountID string) error {
	beneficiaries := []models.Beneficiary{
		{
			UserID:        userID,
			Name:          "Alice Johnson",
			AccountNumber: "AXP100000001",
			BankName:      "Aurix Bank",
		},
		{
			UserID:        userID,
			Name:          "Northstar Rent",
			AccountNumber: "EXT11223344",
			BankName:      "Summit National Bank",
		},
	}
	if err := tx.Create(&beneficiaries).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	transactions := []models.Transaction{
		{
			ReferenceNumber:          "AXP-20261202-0007",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[1].ID,
			BeneficiaryName:          beneficiaries[1].Name,
			BeneficiaryAccountNumber: beneficiaries[1].AccountNumber,
			Amount:                   850.00,
			Currency:                 "USD",
			Description:              "December rent",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-36 * time.Hour),
		},
		{
			ReferenceNumber:          "AXP-20261203-0008",
			SenderAccountID:          accountID,
			BeneficiaryID:            &beneficiaries[0].ID,
			BeneficiaryName:          beneficiaries[0].Name,
			BeneficiaryAccountNumber: beneficiaries[0].AccountNumber,
			Amount:                   45.00,
			Currency:                 "USD",
			Description:              "Coffee and snacks",
			Status:                   models.TransactionStatusCompleted,
			CreatedAt:                now.Add(-8 * time.Hour),
		},
	}

	return tx.Create(&transactions).Error
}
