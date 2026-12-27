package database

import (
	"github.com/google/uuid"
	"time"

	"gorm.io/gorm"
)

type BaseUUIDModel struct {
	ID string `gorm:"type:text;primaryKey"`
}

func (b *BaseUUIDModel) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}

// ============= BETTER AUTH TABLES =============

type User struct {
	ID              string    `gorm:"type:text;primaryKey"`
	Name            string    `gorm:"type:text;not null"`
	Email           string    `gorm:"type:text;not null;uniqueIndex"`
	EmailVerified   bool      `gorm:"column:email_verified;not null;default:0"`
	Image           *string   `gorm:"type:text"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;autoCreateTime:milli"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;autoUpdateTime:milli"`
	Username        *string   `gorm:"type:text;uniqueIndex"`
	DisplayUsername *string   `gorm:"column:display_username;type:text"`
	Role            string    `gorm:"type:text;not null;default:'user'"`

	Sessions              []Session              `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Accounts              []Account              `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Members               []Member               `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Invitations           []Invitation           `gorm:"foreignKey:InviterID;constraint:OnDelete:CASCADE"`
	Wallets               []Wallet               `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Categories            []Category             `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Transactions          []Transaction          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Budgets               []Budget               `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	RecurringTransactions []RecurringTransaction `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	FinancialGoals        []FinancialGoal        `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

func (User) TableName() string { return "user" }

type Session struct {
	ID                   string    `gorm:"type:text;primaryKey"`
	ExpiresAt            time.Time `gorm:"column:expires_at;not null"`
	Token                string    `gorm:"type:text;not null;uniqueIndex"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;autoCreateTime:milli"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;autoUpdateTime:milli"`
	IPAddress            *string   `gorm:"column:ip_address;type:text"`
	UserAgent            *string   `gorm:"column:user_agent;type:text"`
	UserID               string    `gorm:"column:user_id;type:text;not null;index:session_userId_idx"`
	ActiveOrganizationID *string   `gorm:"column:active_organization_id;type:text"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Session) TableName() string { return "session" }

type Account struct {
	ID                    string     `gorm:"type:text;primaryKey"`
	AccountID             string     `gorm:"column:account_id;type:text;not null"`
	ProviderID            string     `gorm:"column:provider_id;type:text;not null"`
	UserID                string     `gorm:"column:user_id;type:text;not null;index:account_userId_idx"`
	AccessToken           *string    `gorm:"column:access_token;type:text"`
	RefreshToken          *string    `gorm:"column:refresh_token;type:text"`
	IDToken               *string    `gorm:"column:id_token;type:text"`
	AccessTokenExpiresAt  *time.Time `gorm:"column:access_token_expires_at"`
	RefreshTokenExpiresAt *time.Time `gorm:"column:refresh_token_expires_at"`
	Scope                 *string    `gorm:"type:text"`
	Password              *string    `gorm:"type:text"`
	Issuer                *string    `gorm:"type:text"`
	CreatedAt             time.Time  `gorm:"column:created_at;not null;autoCreateTime:milli"`
	UpdatedAt             time.Time  `gorm:"column:updated_at;not null;autoUpdateTime:milli"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Account) TableName() string { return "account" }

type Verification struct {
	ID         string    `gorm:"type:text;primaryKey"`
	Identifier string    `gorm:"type:text;not null;index:verification_identifier_idx"`
	Value      string    `gorm:"type:text;not null"`
	ExpiresAt  time.Time `gorm:"column:expires_at;not null"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;autoCreateTime:milli"`
	UpdatedAt  time.Time `gorm:"column:updated_at;not null;autoUpdateTime:milli"`
}

func (Verification) TableName() string { return "verification" }

type Organization struct {
	ID        string    `gorm:"type:text;primaryKey"`
	Name      string    `gorm:"type:text;not null"`
	Slug      string    `gorm:"type:text;not null;uniqueIndex:organization_slug_uidx"`
	Logo      *string   `gorm:"type:text"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	Metadata  *string   `gorm:"type:text"`

	Members               []Member               `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	Invitations           []Invitation           `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	Wallets               []Wallet               `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	Categories            []Category             `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	Transactions          []Transaction          `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	Budgets               []Budget               `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	RecurringTransactions []RecurringTransaction `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
	FinancialGoals        []FinancialGoal        `gorm:"foreignKey:OrganizationID;constraint:OnDelete:CASCADE"`
}

func (Organization) TableName() string { return "organization" }

type Member struct {
	ID             string    `gorm:"type:text;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id;type:text;not null;index:member_organizationId_idx"`
	UserID         string    `gorm:"column:user_id;type:text;not null;index:member_userId_idx"`
	Role           string    `gorm:"type:text;not null;default:'member'"`
	CreatedAt      time.Time `gorm:"column:created_at;not null"`

	Organization Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
	User         User         `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Member) TableName() string { return "member" }

type Invitation struct {
	ID             string    `gorm:"type:text;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id;type:text;not null;index:invitation_organizationId_idx"`
	Email          string    `gorm:"type:text;not null;index:invitation_email_idx"`
	Role           *string   `gorm:"type:text"`
	Status         string    `gorm:"type:text;not null;default:'pending'"`
	ExpiresAt      time.Time `gorm:"column:expires_at;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;autoCreateTime:milli"`
	InviterID      string    `gorm:"column:inviter_id;type:text;not null"`

	Organization Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
	Inviter      User         `gorm:"foreignKey:InviterID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Invitation) TableName() string { return "invitation" }

// ============= APP TABLES =============

type TransactionType string

const (
	TransactionIncome   TransactionType = "income"
	TransactionExpense  TransactionType = "expense"
	TransactionTransfer TransactionType = "transfer"
)

type BudgetPeriod string

const (
	BudgetMonthly BudgetPeriod = "monthly"
	BudgetYearly  BudgetPeriod = "yearly"
)

type RecurringFrequency string

const (
	FrequencyDaily   RecurringFrequency = "daily"
	FrequencyWeekly  RecurringFrequency = "weekly"
	FrequencyMonthly RecurringFrequency = "monthly"
	FrequencyYearly  RecurringFrequency = "yearly"
)

type Wallet struct {
	BaseUUIDModel
	Name           string    `gorm:"type:text;not null"`
	Type           string    `gorm:"type:text;not null;default:'cash'"`
	Balance        int64     `gorm:"type:integer;not null;default:0"`
	Currency       string    `gorm:"type:text;not null;default:'IDR'"`
	OrganizationID *string   `gorm:"column:organization_id;type:text"`
	UserID         string    `gorm:"column:user_id;type:text;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;autoCreateTime"`

	Organization            *Organization          `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
	User                    User                   `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Transactions            []Transaction          `gorm:"foreignKey:WalletID;constraint:OnDelete:CASCADE"`
	ToTransactions          []Transaction          `gorm:"foreignKey:ToWalletID;constraint:OnDelete:CASCADE"`
	RecurringTransactions   []RecurringTransaction `gorm:"foreignKey:WalletID;constraint:OnDelete:CASCADE"`
	ToRecurringTransactions []RecurringTransaction `gorm:"foreignKey:ToWalletID;constraint:OnDelete:CASCADE"`
	FinancialGoals          []FinancialGoal        `gorm:"foreignKey:WalletID;constraint:OnDelete:CASCADE"`
}

func (Wallet) TableName() string { return "wallets" }

type Category struct {
	BaseUUIDModel
	Name           string    `gorm:"type:text;not null"`
	Icon           *string   `gorm:"type:text"`
	Type           string    `gorm:"type:text;not null"`
	OrganizationID *string   `gorm:"column:organization_id;type:text"`
	UserID         string    `gorm:"column:user_id;type:text;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;autoCreateTime"`

	Organization          *Organization          `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
	User                  User                   `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Transactions          []Transaction          `gorm:"foreignKey:CategoryID;constraint:OnDelete:SET NULL"`
	Budgets               []Budget               `gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE"`
	RecurringTransactions []RecurringTransaction `gorm:"foreignKey:CategoryID;constraint:OnDelete:SET NULL"`
}

func (Category) TableName() string { return "categories" }

type Transaction struct {
	BaseUUIDModel
	Amount           int64           `gorm:"type:integer;not null"`
	Type             TransactionType `gorm:"type:text;not null"`
	Description      *string         `gorm:"type:text"`
	Currency         string          `gorm:"type:text;not null;default:'IDR'"`
	ExchangeRate     int64           `gorm:"column:exchange_rate;type:integer;not null;default:1000000"`
	Date             time.Time       `gorm:"not null"`
	WalletID         string          `gorm:"column:wallet_id;type:text;not null"`
	ToWalletID       *string         `gorm:"column:to_wallet_id;type:text"`
	CategoryID       *string         `gorm:"column:category_id;type:text"`
	FromAmount       *int64          `gorm:"column:from_amount;type:integer"`
	AfterTransaction *string         `gorm:"column:after_transaction;type:text"`
	UserID           string          `gorm:"column:user_id;type:text;not null"`
	OrganizationID   *string         `gorm:"column:organization_id;type:text"`
	CreatedAt        time.Time       `gorm:"column:created_at;not null;autoCreateTime"`

	Wallet       Wallet        `gorm:"foreignKey:WalletID;references:ID;constraint:OnDelete:CASCADE"`
	ToWallet     *Wallet       `gorm:"foreignKey:ToWalletID;references:ID;constraint:OnDelete:CASCADE"`
	Category     *Category     `gorm:"foreignKey:CategoryID;references:ID;constraint:OnDelete:SET NULL"`
	User         User          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Organization *Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Transaction) TableName() string { return "transactions" }

type Budget struct {
	BaseUUIDModel
	Amount         int64        `gorm:"type:integer;not null"`
	WalletID       string       `gorm:"column:wallet_id;type:text;not null"`
	Period         BudgetPeriod `gorm:"type:text;not null;default:'monthly'"`
	CategoryID     string       `gorm:"column:category_id;type:text;not null"`
	UserID         string       `gorm:"column:user_id;type:text;not null"`
	OrganizationID *string      `gorm:"column:organization_id;type:text"`
	CreatedAt      time.Time    `gorm:"column:created_at;not null;autoCreateTime"`

	Wallet       Wallet        `gorm:"foreignKey:WalletID;references:ID;constraint:OnDelete:CASCADE"`
	Category     Category      `gorm:"foreignKey:CategoryID;references:ID;constraint:OnDelete:CASCADE"`
	User         User          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Organization *Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
}

func (Budget) TableName() string { return "budgets" }

type RecurringTransaction struct {
	BaseUUIDModel
	Amount         int64              `gorm:"type:integer;not null"`
	Type           TransactionType    `gorm:"type:text;not null"`
	Description    *string            `gorm:"type:text"`
	Frequency      RecurringFrequency `gorm:"type:text;not null"`
	StartDate      time.Time          `gorm:"column:start_date;not null"`
	NextRunDate    time.Time          `gorm:"column:next_run_date;not null"`
	LastRunDate    *time.Time         `gorm:"column:last_run_date"`
	WalletID       string             `gorm:"column:wallet_id;type:text;not null"`
	ToWalletID     *string            `gorm:"column:to_wallet_id;type:text"`
	CategoryID     *string            `gorm:"column:category_id;type:text"`
	UserID         string             `gorm:"column:user_id;type:text;not null"`
	OrganizationID *string            `gorm:"column:organization_id;type:text"`
	IsActive       bool               `gorm:"column:is_active;not null;default:1"`
	CreatedAt      time.Time          `gorm:"column:created_at;not null;autoCreateTime"`

	Wallet       Wallet        `gorm:"foreignKey:WalletID;references:ID;constraint:OnDelete:CASCADE"`
	ToWallet     *Wallet       `gorm:"foreignKey:ToWalletID;references:ID;constraint:OnDelete:CASCADE"`
	Category     *Category     `gorm:"foreignKey:CategoryID;references:ID;constraint:OnDelete:SET NULL"`
	User         User          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Organization *Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
}

func (RecurringTransaction) TableName() string { return "recurring_transactions" }

type FinancialGoal struct {
	BaseUUIDModel
	Name           string     `gorm:"type:text;not null"`
	TargetAmount   int64      `gorm:"column:target_amount;type:integer;not null"`
	CurrentAmount  int64      `gorm:"column:current_amount;type:integer;not null;default:0"`
	Deadline       *time.Time `gorm:"column:deadline"`
	WalletID       string     `gorm:"column:wallet_id;type:text;not null"`
	UserID         string     `gorm:"column:user_id;type:text;not null"`
	OrganizationID *string    `gorm:"column:organization_id;type:text"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null;autoCreateTime"`

	Wallet       Wallet        `gorm:"foreignKey:WalletID;references:ID;constraint:OnDelete:CASCADE"`
	User         User          `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	Organization *Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnDelete:CASCADE"`
}

func (FinancialGoal) TableName() string { return "financial_goals" }
