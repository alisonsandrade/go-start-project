package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/alisonsandrade/go-start-project/internal/config"
	baseDomain "github.com/alisonsandrade/go-start-project/internal/domain"
	"github.com/alisonsandrade/go-start-project/internal/platform/database"
	rolesDomain "github.com/alisonsandrade/go-start-project/internal/roles/domain"
	usersDomain "github.com/alisonsandrade/go-start-project/internal/users/domain"
	pkgDomain "github.com/alisonsandrade/go-start-project/pkg/domain"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

const (
	totalUsers      = 1000
	adminCount      = 20
	batchSize       = 200
	defaultPassword = "<senha123!>"
)

var firstNames = []string{
	"Ana", "Bruno", "Carlos", "Daniela", "Eduardo",
	"Fernanda", "Gabriel", "Helena", "Igor", "Juliana",
	"Lucas", "Mariana", "Natália", "Otávio", "Paula",
	"Rafael", "Sabrina", "Thiago", "Vanessa", "William",
}

var lastNames = []string{
	"Silva", "Santos", "Oliveira", "Souza", "Rodrigues",
	"Ferreira", "Alves", "Pereira", "Lima", "Gomes",
	"Costa", "Ribeiro", "Martins", "Carvalho", "Almeida",
}

var jobTitles = []string{
	"Desenvolvedor(a)", "Analista de Sistemas", "Product Manager",
	"Designer UX/UI", "QA Engineer", "DevOps", "Tech Lead", "Analista de Dados",
}

func main() {
	start := time.Now()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("erro ao carregar configurações: %v", err)
	}

	db, err := database.NewDatabase(cfg)
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}

	// Busca as roles padrão já criadas pelas migrations
	var adminRole, userRole rolesDomain.RoleEntity
	if err := db.Where("name = ?", "ADMIN").First(&adminRole).Error; err != nil {
		log.Fatalf("role ADMIN não encontrada (rode make migrate-up antes): %v", err)
	}
	if err := db.Where("name = ?", "USER").First(&userRole).Error; err != nil {
		log.Fatalf("role USER não encontrada (rode make migrate-up antes): %v", err)
	}

	// Gera o hash bcrypt UMA única vez para todos os 1.000 usuários
	hashedPassword, err := pkgDomain.NewPassword(defaultPassword)
	if err != nil {
		log.Fatalf("erro ao gerar hash da senha padrão: %v", err)
	}

	users := make([]usersDomain.User, 0, totalUsers)
	now := time.Now()

	for i := 1; i <= totalUsers; i++ {
		first := firstNames[i%len(firstNames)]
		last := lastNames[(i/len(firstNames))%len(lastNames)]
		name := fmt.Sprintf("%s %s %d", first, last, i)

		var emailStr string
		var roleID uuid.UUID
		var jobTitle string
		isSuperAdmin := false

		if i <= adminCount {
			emailStr = fmt.Sprintf("user%04d@admin.com", i)
			roleID = adminRole.ID
			jobTitle = "Administrador do Sistema"
			if i == 1 {
				isSuperAdmin = true
			}
		} else {
			emailStr = fmt.Sprintf("user%04d@example.com", i)
			roleID = userRole.ID
			jobTitle = jobTitles[i%len(jobTitles)]
		}

		email, err := pkgDomain.NewEmail(emailStr)
		if err != nil {
			log.Fatalf("e-mail inválido %s: %v", emailStr, err)
		}

		users = append(users, usersDomain.User{
			BaseModel: baseDomain.BaseModel{
				ID:        uuid.New(),
				CreatedAt: now,
				UpdatedAt: now,
			},
			Name:          name,
			Email:         email,
			Password:      hashedPassword,
			Phone:         fmt.Sprintf("(75) 9%04d-%04d", 8000+(i%1999), i%10000),
			RoleID:        roleID,
			JobTitle:      jobTitle,
			Bio:           fmt.Sprintf("Usuário fictício #%d gerado para testes de carga e paginação.", i),
			IsActive:      i%15 != 0, // ~6% inativos para testar filtros
			IsSuperAdmin:  isSuperAdmin,
			EmailVerified: i%10 != 0, // ~10% não verificados
		})
	}

	// Insere em lotes ignorando e-mails já existentes (idempotente)
	res := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoNothing: true,
	}).CreateInBatches(&users, batchSize)

	if res.Error != nil {
		log.Fatalf("erro ao inserir usuários no seed: %v", res.Error)
	}

	fmt.Printf("Seed finalizado em %s | %d novos usuários inseridos (de %d preparados).\n",
		time.Since(start).Round(time.Millisecond), res.RowsAffected, totalUsers)
	fmt.Printf("Admins: user0001@admin.com até user%04d@admin.com | Senha padrão: %s\n",
		adminCount, defaultPassword)

	os.Exit(0)
}
