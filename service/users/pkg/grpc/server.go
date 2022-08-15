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
	"github.com/parsaakbari1209/arex/proto/shared"
	"github.com/parsaakbari1209/arex/proto/users"
	"github.com/parsaakbari1209/arex/service/users/pkg/model"
	repositoryinvestors "github.com/parsaakbari1209/arex/service/users/pkg/repository/investors"
	repositoryissuers "github.com/parsaakbari1209/arex/service/users/pkg/repository/issuers"
	repositoryusers "github.com/parsaakbari1209/arex/service/users/pkg/repository/users"
)

var (
	ErrInvalidArgumentDisplayName = status.Error(codes.InvalidArgument, "invalid argument display_name")
	ErrInvalidArgumentEmail       = status.Error(codes.InvalidArgument, "invalid argument name")
	ErrInvalidArgumentName        = status.Error(codes.InvalidArgument, "invalid argument name")
	ErrInvalidArgumentPassword    = status.Error(codes.InvalidArgument, "invalid argument password")
	ErrInvalidArgumentUserName    = status.Error(codes.InvalidArgument, "invalid argument user_name")
	ErrInvalidArgumentVersion     = status.Error(codes.InvalidArgument, "invalid argument version")

	ErrInvestorNotFound = status.Error(codes.NotFound, "investor not found")
	ErrIssuerNotFound   = status.Error(codes.NotFound, "issuer not found")
	ErrUserNotFound     = status.Error(codes.NotFound, "user not found")

	ErrUnknown = status.Error(codes.Unknown, "unknown error")
)

type Server struct {
	users.UnimplementedUsersServer

	logger              *zap.Logger
	investorsRepository repositoryinvestors.Repository
	issuersRepository   repositoryissuers.Repository
	usersRepository     repositoryusers.Repository
}

func NewServer(
	logger *zap.Logger,
	investorsRepository repositoryinvestors.Repository,
	issuersRepository repositoryissuers.Repository,
	usersRepository repositoryusers.Repository,
) users.UsersServer {
	return &Server{
		logger:              logger,
		investorsRepository: investorsRepository,
		issuersRepository:   issuersRepository,
		usersRepository:     usersRepository,
	}
}

func (s *Server) GetInvestor(ctx context.Context, req *users.GetInvestorRequest) (*users.Investor, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	investor, err := s.investorsRepository.GetInvestor(ctx, id)
	if err != nil {
		if errors.Is(err, repositoryinvestors.ErrInvestorNotFound) {
			return nil, ErrInvestorNotFound
		}

		s.logger.Error(
			"failed to get investor",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvestorFromModel(investor), nil
}

func (s *Server) CreateInvestor(ctx context.Context, req *users.CreateInvestorRequest) (*users.Investor, error) {
	userID := req.GetUserName()
	if userID == "" {
		return nil, ErrInvalidArgumentUserName
	}

	in := model.Investor{
		UserID: userID,
	}

	investor, err := s.investorsRepository.CreateInvestor(ctx, in)
	if err != nil {
		s.logger.Error(
			"failed to create investor",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvestorFromModel(investor), nil
}

func (s *Server) UpdateInvestor(ctx context.Context, req *users.UpdateInvestorRequest) (*users.Investor, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	version := req.GetVersion()
	if version == 0 {
		return nil, ErrInvalidArgumentVersion
	}

	in := model.Investor{
		ID:      id,
		Version: version,
		Balance: *money.New(req.GetBalance().GetAmount(), req.GetBalance().GetCurrencyCode()),
	}

	investor, err := s.investorsRepository.UpdateInvestor(ctx, in)
	if err != nil {
		if errors.Is(err, repositoryinvestors.ErrInvestorNotFound) {
			return nil, ErrInvestorNotFound
		}

		s.logger.Error(
			"failed to update investor",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertInvestorFromModel(investor), nil
}

func (s *Server) DeleteInvestor(ctx context.Context, req *users.DeleteInvestorRequest) (*emptypb.Empty, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	if _, err := s.investorsRepository.DeleteInvestor(ctx, id); err != nil {
		if errors.Is(err, repositoryinvestors.ErrInvestorNotFound) {
			return nil, ErrInvestorNotFound
		}

		s.logger.Error(
			"failed to delete investor",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetIssuer(ctx context.Context, req *users.GetIssuerRequest) (*users.Issuer, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	issuer, err := s.issuersRepository.GetIssuer(ctx, id)
	if err != nil {
		if errors.Is(err, repositoryissuers.ErrIssuerNotFound) {
			return nil, ErrIssuerNotFound
		}

		s.logger.Error(
			"failed to get issuer",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertIssuerFromModel(issuer), nil
}

func (s *Server) CreateIssuer(ctx context.Context, req *users.CreateIssuerRequest) (*users.Issuer, error) {
	userID := req.GetUserName()
	if userID == "" {
		return nil, ErrInvalidArgumentUserName
	}

	in := model.Issuer{
		UserID: userID,
	}

	issuer, err := s.issuersRepository.CreateIssuer(ctx, in)
	if err != nil {
		s.logger.Error(
			"failed to create issuer",
			zap.String("user_id", userID),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertIssuerFromModel(issuer), nil
}

func (s *Server) UpdateIssuer(ctx context.Context, req *users.UpdateIssuerRequest) (*users.Issuer, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	version := req.GetVersion()
	if version == 0 {
		return nil, ErrInvalidArgumentVersion
	}

	in := model.Issuer{
		ID:      id,
		Version: version,
		Balance: *money.New(req.GetBalance().GetAmount(), req.GetBalance().GetCurrencyCode()),
	}

	issuer, err := s.issuersRepository.UpdateIssuer(ctx, in)
	if err != nil {
		if errors.Is(err, repositoryissuers.ErrIssuerNotFound) {
			return nil, ErrIssuerNotFound
		}

		s.logger.Error(
			"failed to update issuer",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertIssuerFromModel(issuer), nil
}

func (s *Server) DeleteIssuer(ctx context.Context, req *users.DeleteIssuerRequest) (*emptypb.Empty, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	if _, err := s.issuersRepository.DeleteIssuer(ctx, id); err != nil {
		if errors.Is(err, repositoryissuers.ErrIssuerNotFound) {
			return nil, ErrIssuerNotFound
		}

		s.logger.Error(
			"failed to delete issuer",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) GetUser(ctx context.Context, req *users.GetUserRequest) (*users.User, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, repositoryusers.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		s.logger.Error(
			"failed to get user",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertUserFromModel(user), nil
}

func (s *Server) CreateUser(ctx context.Context, req *users.CreateUserRequest) (*users.User, error) {
	email := req.GetEmail()
	if email == "" {
		return nil, ErrInvalidArgumentEmail
	}

	name := req.GetDisplayName()
	if name == "" {
		return nil, ErrInvalidArgumentDisplayName
	}

	password := req.GetPassword()
	if password == "" {
		return nil, ErrInvalidArgumentPassword
	}

	in := model.User{
		Name:     name,
		Email:    email,
		Password: password,
	}

	user, err := s.usersRepository.CreateUser(ctx, in)
	if err != nil {
		s.logger.Error(
			"failed to create user",
			zap.String("email", email),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertUserFromModel(user), nil
}

func (s *Server) UpdateUser(ctx context.Context, req *users.UpdateUserRequest) (*users.User, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	in := model.User{
		ID:       id,
		Name:     req.GetDisplayName(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}

	user, err := s.usersRepository.UpdateUser(ctx, in)
	if err != nil {
		if errors.Is(err, repositoryusers.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		s.logger.Error(
			"failed to update user",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return convertUserFromModel(user), nil
}

func (s *Server) DeleteUser(ctx context.Context, req *users.DeleteUserRequest) (*emptypb.Empty, error) {
	id := req.GetName()
	if id == "" {
		return nil, ErrInvalidArgumentName
	}

	if _, err := s.usersRepository.DeleteUser(ctx, id); err != nil {
		if errors.Is(err, repositoryusers.ErrUserNotFound) {
			return nil, ErrUserNotFound
		}

		s.logger.Error(
			"failed to delete user",
			zap.String("id", id),
			zap.Error(err),
		)
		return nil, ErrUnknown
	}

	return &emptypb.Empty{}, nil
}

func convertInvestorFromModel(in model.Investor) *users.Investor {
	return &users.Investor{
		Name:       in.ID,
		CreateTime: timestamppb.New(in.CreatedAt),
		Version:    in.Version,
		UserName:   in.UserID,
		Balance: &shared.Money{
			Amount:       in.Balance.Amount(),
			CurrencyCode: in.Balance.Currency().Code,
		},
	}
}

func convertIssuerFromModel(in model.Issuer) *users.Issuer {
	return &users.Issuer{
		Name:       in.ID,
		CreateTime: timestamppb.New(in.CreatedAt),
		Version:    in.Version,
		UserName:   in.UserID,
		Balance: &shared.Money{
			Amount:       in.Balance.Amount(),
			CurrencyCode: in.Balance.Currency().Code,
		},
	}
}

func convertUserFromModel(in model.User) *users.User {
	return &users.User{
		Name:        in.ID,
		CreateTime:  timestamppb.New(in.CreatedAt),
		DisplayName: in.Name,
		Email:       in.Email,
	}
}
