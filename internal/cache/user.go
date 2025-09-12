package cache

import "context"

const emailPrefix = "email:"

func (r *RedisCache) GetEmailCode(ctx context.Context, email string) (string, error) {
	emailCode := r.client.Get(ctx, emailPrefix+email)

	return emailCode.String(), nil
}

func (r *RedisCache) SetEmailCode(ctx context.Context, email, emailCode string) error {
	return r.client.Set(ctx, emailPrefix+email, emailCode, r.emailCodeDuration).Err()
}
