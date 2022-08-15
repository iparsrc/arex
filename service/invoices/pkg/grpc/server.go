package grpc

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Rhymond/go-money"
	"github.com/parsaakbari1209/arex/proto/invoices"
	"github.com/parsaakbari1209/arex/proto/shared"
	"github.com/parsaakbari1209/arex/service/invoices/pkg/model"
	repositorybids "github.com/parsaakbari1209/arex/service/invoices/pkg/repository/bids"
	repositoryinvoices "github.com/parsaakbari1209/arex/service/invoices/pkg/repository/invoices"
	invoicelifecycle "github.com/parsaakbari1209/arex/service/invoices/pkg/workflow/invoice-lifecycle"
)

var (
	ErrInvalidArgumentInvestorName = status.Error(codes.InvalidArgument, "invalid argument investor_name")
	ErrInvalidArgumentInvoiceName  = status.Error(codes.InvalidArgument, "invalid argument invoice_name")
	ErrInvalidArgumentIssuerName   = status.Error(codes.InvalidArgument, "invalid argument issuer_name")
	ErrInvalidArgumentName         = status.Error(codes.InvalidArgument, "invalid argument name")
	ErrInvalidArgumentValue        = status.Error(codes.InvalidArgument, "invalid argument value")

	ErrBidNotFound     = status.Error(codes.NotFound, "bid not found")
	ErrInvoiceNotFound = status.Error(codes.NotFound, "invoice not found")

	ErrUnknown = status.Error(codes.Unknown, "unknown error")
)

type Server struct {
	invoices.UnimplementedInvoicesServer

	logger                  *zap.Logger
	bidsRepository          repositorybids.Repository
	invoicesRepository      repositoryinvoices.Repository
	invoiceLifecycleStarter *invoicelifecycle.Starter
}

func NewServer(
	logger *zap.Logger,
	bidsRepository repositorybids.Repository,
	invoicesRepository repositoryinvoices.Repository,
	invoiceLifecycleStarter *invoicelifecycle.Starter,
) invoices.InvoicesServer {
	return &Server{
		logger:                  logger,
		bidsRepository:          bidsRepository,
		invoicesRepository:      invoicesRepository,
		invoiceLifecycleStarter: invoiceLifecycleStarter,
	}
}

func (s *Server) GetBid(ctx context.Context, req *invoices.GetBidRequest) (*invoices.Bid, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	bid, err := s.bidsRepository.GetBid(ctx, id)
	if err != nil {
		if errors.Is(err, repositorybids.ErrBidNotFound) {
			return nil, ErrBidNotFound
		}

		s.logger.Error(
			"failed to get bid",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertBidFromModel(bid), nil
}

func (s *Server) CreateBid(ctx context.Context, req *invoices.CreateBidRequest) (*invoices.Bid, error) {
	invoiceID := req.GetInvoiceName()
	if invoiceID == "" {
		return nil, ErrInvalidArgumentInvoiceName
	}

	investorID := req.GetInvestorName()
	if investorID == "" {
		return nil, ErrInvalidArgumentInvestorName
	}

	in := model.Bid{
		InvoiceID:  invoiceID,
		InvestorID: investorID,
	}

	bid, err := s.bidsRepository.CreateBid(ctx, in)
	if err != nil {
		s.logger.Error(
			"failed to create bid",
			zap.String("invoice_id", invoiceID),
			zap.String("investor_id", investorID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.BidCreated(ctx, bid); err != nil {
		s.logger.Error(
			"failed to signal temporal on bid create",
			zap.String("invoice_id", invoiceID),
			zap.String("investor_id", investorID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertBidFromModel(bid), nil
}

func (s *Server) UpdateBid(ctx context.Context, req *invoices.UpdateBidRequest) (*invoices.Bid, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	in := model.Bid{
		ID: id,
	}

	bid, err := s.bidsRepository.UpdateBid(ctx, in)
	if err != nil {
		if errors.Is(err, repositorybids.ErrBidNotFound) {
			return nil, ErrBidNotFound
		}

		s.logger.Error(
			"failed to update bid",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.BidUpdated(ctx, bid); err != nil {
		s.logger.Error(
			"failed to signal temporal on bid update",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertBidFromModel(bid), nil
}

func (s *Server) DeleteBid(ctx context.Context, req *invoices.DeleteBidRequest) (*emptypb.Empty, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	bid, err := s.bidsRepository.DeleteBid(ctx, id)
	if err != nil {
		if errors.Is(err, repositorybids.ErrBidNotFound) {
			return nil, ErrBidNotFound
		}

		s.logger.Error(
			"failed to delete bid",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.BidDeleted(ctx, bid); err != nil {
		s.logger.Error(
			"failed to signal temporal on bid delete",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetInvoice(ctx context.Context, req *invoices.GetInvoiceRequest) (*invoices.Invoice, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	invoice, err := s.invoicesRepository.GetInvoice(ctx, id)
	if err != nil {
		if errors.Is(err, repositoryinvoices.ErrInvoiceNotFound) {
			return nil, ErrInvoiceNotFound
		}

		s.logger.Error(
			"failed to get invoice",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvoiceFromModel(invoice), nil
}

func (s *Server) CreateInvoice(ctx context.Context, req *invoices.CreateInvoiceRequest) (*invoices.Invoice, error) {
	issuerID := req.GetIssuerName()
	if issuerID == "" {
		return nil, ErrInvalidArgumentIssuerName
	}

	value := req.GetValue()
	if value == nil {
		return nil, ErrInvalidArgumentValue
	}

	in := model.Invoice{
		Status:   model.StatusOpen,
		IssuerID: issuerID,
		Value:    *money.New(value.GetAmount(), value.GetCurrencyCode()),
	}

	invoice, err := s.invoicesRepository.CreateInvoice(ctx, in)
	if err != nil {
		s.logger.Error(
			"failed to create invoice",
			zap.String("issuer_id", issuerID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.InvoiceCreated(ctx, invoice); err != nil {
		s.logger.Error(
			"failed to signal temporal on invoice create",
			zap.String("issuer_id", issuerID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvoiceFromModel(invoice), nil
}

func (s *Server) UpdateInvoice(ctx context.Context, req *invoices.UpdateInvoiceRequest) (*invoices.Invoice, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	in := model.Invoice{
		ID:         id,
		Status:     model.Status(req.GetStatus()),
		InvestorID: req.GetInvestorName(),
	}

	invoice, err := s.invoicesRepository.UpdateInvoice(ctx, in)
	if err != nil {
		if errors.Is(err, repositoryinvoices.ErrInvoiceNotFound) {
			return nil, ErrInvoiceNotFound
		}

		s.logger.Error(
			"failed to update invoice",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.InvoiceUpdated(ctx, invoice); err != nil {
		s.logger.Error(
			"failed to signal temporal on invoice update",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvoiceFromModel(invoice), nil
}

func (s *Server) DeleteInvoice(ctx context.Context, req *invoices.DeleteInvoiceRequest) (*emptypb.Empty, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	invoice, err := s.invoicesRepository.DeleteInvoice(ctx, id)
	if err != nil {
		if errors.Is(err, repositoryinvoices.ErrInvoiceNotFound) {
			return nil, ErrInvoiceNotFound
		}

		s.logger.Error(
			"failed to delete invoice",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	if err := s.invoiceLifecycleStarter.InvoiceDeleted(ctx, invoice); err != nil {
		s.logger.Error(
			"failed to signal temporal on invoice delete",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return &emptypb.Empty{}, nil
}

func convertBidFromModel(in model.Bid) *invoices.Bid {
	return &invoices.Bid{
		Name:         in.ID,
		CreateTime:   timestamppb.New(in.CreatedAt),
		InvoiceName:  in.InvoiceID,
		InvestorName: in.InvestorID,
	}
}

func convertInvoiceFromModel(in model.Invoice) *invoices.Invoice {
	return &invoices.Invoice{
		Name:         in.ID,
		CreateTime:   timestamppb.New(in.CreatedAt),
		Status:       invoices.Status(in.Status),
		IssuerName:   in.IssuerID,
		InvestorName: in.InvestorID,
		Value: &shared.Money{
			Amount:       in.Value.Amount(),
			CurrencyCode: in.Value.Currency().Code,
		},
	}
}
