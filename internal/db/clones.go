package db

import (
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type CloneBot struct {
	BotID       int64  `bson:"bot_id"`
	Token       string `bson:"token"`
	UserID      int64  `bson:"user_id"`
	Username    string `bson:"username"`
	Name        string `bson:"name"`
	Support     string `bson:"support"`
	Channel     string `bson:"channel"`
	CustomThumb string `bson:"custom_thumb"`
}

func (db *Database) cloneCol() interface{} {
	return db.DB.Collection("clonebotdb")
}

// GetAllClones returns every saved clone bot from the existing MAHI MongoDB collection.
func (db *Database) GetAllClones() ([]CloneBot, error) {
	ctx, cancel := db.ctx()
	defer cancel()

	cur, err := db.DB.Collection("clonebotdb").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []CloneBot
	for cur.Next(ctx) {
		var raw bson.M
		if err := cur.Decode(&raw); err != nil {
			continue
		}
		c := CloneBot{
			BotID:       toInt64(raw["bot_id"]),
			Token:       toString(raw["token"]),
			UserID:      toInt64(raw["user_id"]),
			Username:    toString(raw["username"]),
			Name:        toString(raw["name"]),
			Support:     toString(raw["support"]),
			Channel:     toString(raw["channel"]),
			CustomThumb: toString(raw["custom_thumb"]),
		}
		if c.Token != "" {
			out = append(out, c)
		}
	}
	return out, nil
}

// SaveClone inserts or updates a clone bot record in clonebotdb, cloneownerdb, and clonebotnamedb.
func (db *Database) SaveClone(c CloneBot) error {
	ctx, cancel := db.ctx()
	defer cancel()

	opts := options.UpdateOne().SetUpsert(true)
	_, err := db.DB.Collection("clonebotdb").UpdateOne(
		ctx,
		bson.M{"bot_id": c.BotID},
		bson.M{"$set": bson.M{
			"bot_id":   c.BotID,
			"token":    c.Token,
			"user_id":  c.UserID,
			"username": c.Username,
			"name":     c.Name,
		}},
		opts,
	)
	if err != nil {
		return err
	}

	_, _ = db.DB.Collection("cloneownerdb").UpdateOne(
		ctx,
		bson.M{"bot_id": c.BotID},
		bson.M{"$set": bson.M{"bot_id": c.BotID, "user_id": c.UserID}},
		opts,
	)
	if c.Username != "" {
		_, _ = db.DB.Collection("clonebotnamedb").UpdateOne(
			ctx,
			bson.M{"bot_id": c.BotID},
			bson.M{"$set": bson.M{"bot_id": c.BotID, "user_name": c.Username}},
			opts,
		)
	}
	return nil
}

// DeleteClone removes a clone bot by bot_id or token.
func (db *Database) DeleteClone(botID int64) error {
	ctx, cancel := db.ctx()
	defer cancel()

	filter := bson.M{"bot_id": bson.M{"$in": bson.A{botID, fmt.Sprintf("%d", botID)}}}
	_, err := db.DB.Collection("clonebotdb").DeleteMany(ctx, filter)
	_, _ = db.DB.Collection("cloneownerdb").DeleteMany(ctx, filter)
	_, _ = db.DB.Collection("clonebotnamedb").DeleteMany(ctx, filter)
	return err
}

// GetUserClones returns all clones owned by a given user_id.
func (db *Database) GetUserClones(userID int64) ([]CloneBot, error) {
	all, err := db.GetAllClones()
	if err != nil {
		return nil, err
	}
	var owned []CloneBot
	for _, c := range all {
		if c.UserID == userID {
			owned = append(owned, c)
		}
	}
	return owned, nil
}

// GetCloneOwner returns the owner user_id for a clone bot.
func (db *Database) GetCloneOwner(botID int64) int64 {
	ctx, cancel := db.ctx()
	defer cancel()

	filter := bson.M{"bot_id": bson.M{"$in": bson.A{botID, fmt.Sprintf("%d", botID)}}}
	var raw bson.M
	if err := db.DB.Collection("cloneownerdb").FindOne(ctx, filter).Decode(&raw); err == nil {
		if uid := toInt64(raw["user_id"]); uid != 0 {
			return uid
		}
	}
	if err := db.DB.Collection("clonebotdb").FindOne(ctx, filter).Decode(&raw); err == nil {
		return toInt64(raw["user_id"])
	}
	return 0
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case int32:
		return int64(val)
	case int:
		return int64(val)
	case float64:
		return int64(val)
	case string:
		var n int64
		_, _ = fmt.Sscanf(strings.TrimSpace(val), "%d", &n)
		return n
	default:
		return 0
	}
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", v))
}
