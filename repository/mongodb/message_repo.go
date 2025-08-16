package mongodb

import (
	"context"
	"messenger/models"
	"messenger/repo"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBMessageRepo struct {
	Collection *mongo.Collection
}

func NewMongoDBMessageRepo(collection *mongo.Collection) repo.MessageRepository {
	return &MongoDBMessageRepo{Collection: collection}
}

func (r *MongoDBMessageRepo) SaveMessage(msg *models.Message) error {
	_, err := r.Collection.InsertOne(context.TODO(), msg)
	return err
}

func (r *MongoDBMessageRepo) GetMessagesForUser(userID string, limit int) ([]models.Message, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"sender_id": userID},
			{"recipient_id": userID},
		},
	}

	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.M{"timestamp": -1})

	cursor, err := r.Collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var messages []models.Message
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MongoDBMessageRepo) GetPendingMessages(userID string) ([]models.Message, error) {
	filter := bson.M{
		"recipient_id": userID,
		"delivered":    false,
	}

	cursor, err := r.Collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var messages []models.Message
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MongoDBMessageRepo) MarkAsDelivered(messageID uint) error {
	// В MongoDB ID - это ObjectID, но мы храним его как string
	// Для простоты будем искать по ID (можно улучшить)
	objectID, err := primitive.ObjectIDFromHex(strconv.Itoa(int(messageID)))
	if err != nil {
		return err
	}

	_, err = r.Collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"delivered": true}},
	)
	return err
}

func (r *MongoDBMessageRepo) GetChatHistory(userID1, userID2 string, limit int) ([]models.Message, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"sender_id": userID1, "recipient_id": userID2},
			{"sender_id": userID2, "recipient_id": userID1},
		},
	}

	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.M{"timestamp": 1}) // ASC для истории

	cursor, err := r.Collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var messages []models.Message
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}

	return messages, nil
}
