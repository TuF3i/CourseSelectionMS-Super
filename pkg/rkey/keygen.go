package rkey

import "strings"

func (r *RedisKeyGen) GenCourseSelectionStatusKey() string {
	return "courseSelection:status"
}

func (r *RedisKeyGen) GenCourseIDsKey() string {
	return "course:allID"
}

func (r *RedisKeyGen) GenCourseStockKey(courseID string) string {
	b := r.BuilderPool.Get().(*strings.Builder)
	b.Reset()

	b.Grow(len(courseID) + 13)
	b.WriteString("course:")
	b.WriteString(courseID)
	b.WriteString(":stock")
	key := b.String()

	r.BuilderPool.Put(b)
	return key
}

func (r *RedisKeyGen) GenCourseInfoKey(courseID string) string {
	b := r.BuilderPool.Get().(*strings.Builder)
	b.Reset()

	b.Grow(len(courseID) + 12)
	b.WriteString("course:")
	b.WriteString(courseID)
	b.WriteString(":info")
	key := b.String()

	r.BuilderPool.Put(b)
	return key
}

func (r *RedisKeyGen) GenCourseUsersKey(courseID string) string {
	
}
