package di

import (
	"log/slog"

	"github.com/google/wire"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/application/command"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/application/query"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/banktransfer"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/invoice"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/journalentry"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/domain/service"
	infraMySQL "github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/mysql"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/infrastructure/repository"
	"github.com/Kotaro-Yamagishi/expense-ddd/internal/interface/handler"
)

// App はアプリケーション全体の依存をまとめる構造体
type App struct {
	InvoiceHandler      *handler.InvoiceHandler
	MemberHandler       *handler.MemberHandler
	ApprovalRuleHandler *handler.ApprovalRuleHandler
	Logger              *slog.Logger
}

// repositorySet はリポジトリ層のプロバイダ
//
// クエリ系ユースケースは *MySQLInvoiceRepository / *MySQLMemberRepository の具体型を要求するため、
// 具体型を提供しつつ、コマンド系が依存するドメインインタフェースへバインドする。
var repositorySet = wire.NewSet(
	repository.NewMySQLInvoiceRepository,
	wire.Bind(new(invoice.Repository), new(*repository.MySQLInvoiceRepository)),
	repository.NewMySQLJournalEntryRepository,
	wire.Bind(new(journalentry.Repository), new(*repository.MySQLJournalEntryRepository)),
	repository.NewMySQLBankTransferRepository,
	wire.Bind(new(banktransfer.Repository), new(*repository.MySQLBankTransferRepository)),
	repository.NewMySQLMemberRepository,
	repository.NewMySQLApprovalRuleRepository,
	infraMySQL.NewMySQLTransactionManager,
	wire.Bind(new(domain.TransactionManager), new(*infraMySQL.MySQLTransactionManager)),
)

// domainServiceSet はドメインサービス層のプロバイダ
var domainServiceSet = wire.NewSet(
	service.NewInvoiceJournalService,
	service.NewClearingJournalService,
	service.NewTransferEligibilityService,
	service.NewApprovalRuleService,
)

// commandUsecaseSet はコマンドユースケース層のプロバイダ
var commandUsecaseSet = wire.NewSet(
	command.NewReceiveInvoiceUsecase,
	command.NewSubmitInvoiceUsecase,
	command.NewApproveInvoiceUsecase,
	command.NewRejectInvoiceUsecase,
	command.NewConfirmJournalUsecase,
	command.NewGenerateTransferUsecase,
	command.NewCompleteTransferUsecase,
)

// queryUsecaseSet はクエリユースケース層のプロバイダ
var queryUsecaseSet = wire.NewSet(
	query.NewListInvoicesUsecase,
	query.NewGetInvoiceDetailUsecase,
	query.NewCreateMemberUsecase,
	query.NewListMembersUsecase,
)

// handlerSet はハンドラ層のプロバイダ
var handlerSet = wire.NewSet(
	handler.NewInvoiceHandler,
	handler.NewMemberHandler,
	handler.NewApprovalRuleHandler,
)
