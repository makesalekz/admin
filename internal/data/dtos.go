package data

type UpdateUserDto struct {
	Name     string
	Bio      string
	Avatar   string
	Timezone string
}
type GetUserFilterDto struct {
	UserId int64
	Phone  string
	Email  string
}

type GetUsersFilterDto struct {
	UsersIds []int64
	Phones   []string
	Emails   []string
}
