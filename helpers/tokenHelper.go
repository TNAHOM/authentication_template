package helpers

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/TNAHOM/ATS-system2/initializers"
	"github.com/TNAHOM/ATS-system2/models"
	jwt "github.com/dgrijalva/jwt-go"
	"gorm.io/gorm"
)

type SignedDetails struct {
	Email     string
	FirstName string
	LastName  string
	Uid       string
	UserType  string
	jwt.StandardClaims
}

func getSecretKey() string {
	return os.Getenv("SECRET_KEY")
}

// func getECDSAPrivateKey() (*ecdsa.PrivateKey, error) {
// 	secretKey := getSecretKey()
// 	pemData := []byte(secretKey)
// 	block, _ := pem.Decode(pemData)
// 	if block == nil {
// 		return nil, fmt.Errorf("failed to parse PEM block: input was %q", secretKey)
// 	}
// 	key, err := x509.ParseECPrivateKey(block.Bytes)
// 	if err != nil {
// 		return nil, err
// 	}
// 	return key, nil
// }

func GenerateTokens(email, firstName, lastName, userType, uid string) (signedToken string, signedRefreshToken string, err error) {
	claims := &SignedDetails{
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Uid:       uid,
		UserType:  userType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Local().Add(time.Hour * time.Duration(24)).Unix(),
		},
	}

	refreshClaims := &SignedDetails{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Local().Add(time.Hour * time.Duration(168)).Unix(),
		},
	}
	PrivateKey := getSecretKey()
	// if err != nil {
	// 	return "", "", err
	// }
	token, errToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(PrivateKey))

	refreshToken, errRefresh := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(PrivateKey))

	if errToken != nil {
		// log.Panic(errToken)
		return "", "", err
	}

	if errRefresh != nil {
		// log.Panic(errRefresh)
		return "", "", err
	}

	return token, refreshToken, nil

}

func ValidateToken(signedToken string) (claims *SignedDetails, msg error) {
	getEnvSecret := getSecretKey()

	token, err := jwt.ParseWithClaims(
		signedToken,
		&SignedDetails{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(getEnvSecret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*SignedDetails)
	if !ok {
		// msg = fmt.Sprint("the token is invalid")
		return nil, errors.New("the token is invalid")
	}

	if claims.ExpiresAt < time.Now().Local().Unix() {
		// msg = fmt.Sprintf("token is expired")
		// msg = err.Error()
		return nil, errors.New("token is expired")
	}

	return claims, nil

}

func UpdateTokens(db *gorm.DB, signedToken string, signedRefreshToken string, userId string) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	// prepare the fields to update
	updateObj := map[string]interface{}{
		"token":         signedToken,
		"refresh_token": signedRefreshToken,
		"updated_at":    time.Now(),
	}

	// upsert logic: update if exists, insert if not
	initializers.DB.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", userId).
		Assign(updateObj). // assigns values for insert if not found
		FirstOrCreate(&models.User{})
	defer cancel()
}
