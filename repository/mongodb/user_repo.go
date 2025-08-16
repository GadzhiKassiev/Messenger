package mongodb

import (
	"context"
	"messenger/models"
	"messenger/repo"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoDBUserRepo struct {
	Collection *mongo.Collection
}

func NewMongoDBUserRepo(collection *mongo.Collection) repo.UserRepository {
	return &MongoDBUserRepo{Collection: collection}
}

func (r *MongoDBUserRepo) CreateUser(user *models.User) error {
	_, err := r.Collection.InsertOne(context.TODO(), user)
	return err
}

func (r *MongoDBUserRepo) GetUserByName(name string) (*models.User, error) {
	var user models.User
	err := r.Collection.FindOne(context.TODO(), bson.M{"name": name}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *MongoDBUserRepo) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := r.Collection.FindOne(context.TODO(), bson.M{"id": id}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *MongoDBUserRepo) GetAllUsers() ([]models.User, error) {
	cursor, err := r.Collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var users []models.User
	if err = cursor.All(context.TODO(), &users); err != nil {
		return nil, err
	}

	return users, nil
}
