# Документация действий администратора

## Схема взаимодействия с системой

```
Форма 1. Просмотр списка товаров
    ├── Форма 11. Информация о товаре → Таблица 1. Товары
    ├── Запрос 11. Поиск товара по названию/артикулу → Таблица 1. Товары
    └── Запрос 12. Удаление товара → Отчёт 12. Список удалённых товаров
                                    ↑
                     Таблица 2. Поставки ──┘
```

---

## 1. Главное окно администратора

**Функция:** `ShowAdminMainWindow()`
**Файл:** [app/admin_main_window.go:50](app/admin_main_window.go#L50)

### Доступные действия:
1. **Пользователи** - переход к управлению пользователями
2. **Дисциплины** - переход к управлению предметами
3. **Группы** - переход к управлению группами
4. **Расписание** - переход к управлению расписанием
5. **Импорт данных** - массовый импорт данных из JSON

---

## 2. Управление пользователями

### 2.1. Просмотр списка пользователей

**Функция:** `ShowAdminUsersWindow()`
**Файл:** [app/admin_main_window.go:755](app/admin_main_window.go#L755)

**Запрос к БД:**
```sql
SELECT
    u.id,
    u.username,
    u.email,
    u.group_id,
    g.code as group_code,
    u.phone_number,
    u.role,
    u.created_at,
    u.last_login,
    u.password_hash
FROM users u
LEFT JOIN student_groups g ON u.group_id = g.id
WHERE ...filters...
ORDER BY ...order...
```

**Сервис:** `userService.GetUsersWithFilterOrdered()`

#### Фильтрация:
- **По поисковому запросу** (username, email, phone)
- **По роли** (Админ, Студент, Преподаватель)
- **По дате создания** (диапазон дат)
- **По последнему входу** (диапазон дат)

#### Сортировка:
- ID (↑/↓)
- ФИО (↑/↓)
- Группа (↑/↓)
- Почта (↑/↓)
- Номер телефона (↑/↓)
- Роль (↑/↓)
- Дата создания (↑/↓)
- Хэш пароля (↑/↓)

### 2.2. Создание пользователя

**Действие:** Нажатие кнопки "+" → "Создать одного пользователя"

**Запрос к БД:**
```sql
INSERT INTO users (
    username,
    password_hash,
    email,
    phone_number,
    role,
    group_id
) VALUES ($1, $2, $3, $4, $5, $6)
```

**Сервис:** `userService.CreateUser()`

**Валидация:**
- **ФИО:** `[а-яА-ЯЁё]+\s+[а-яА-ЯЁё]+\s+[а-яА-ЯЁё]+`
- **Email:** `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
- **Пароль:** `^.{12,}$` (минимум 12 символов)
- **Телефон:** `^(?:\+7|8)?9(?:\d{9})$`
- **Роль:** Выбор из списка (Студент, Преподаватель)

### 2.3. Редактирование пользователя

**Действие:** Клик по ячейке в таблице пользователей

#### 2.3.1. Удаление пользователя (клик по ID)

**Запрос к БД:**
```sql
DELETE FROM users WHERE id = $1
```

**Сервис:** `userService.DeleteUser()`

#### 2.3.2. Редактирование ФИО (клик по ФИО)

**Запрос к БД:**
```sql
UPDATE users
SET username = $1
WHERE id = $2
```

**Сервис:** `userService.UpdateUser()`

#### 2.3.3. Изменение группы (клик по группе)

**Запрос к БД:**
```sql
-- Получение группы по коду
SELECT id, code FROM student_groups WHERE code = $1;

-- Обновление пользователя
UPDATE users
SET group_id = $1
WHERE id = $2
```

**Сервис:** `groupsService.GetGroupByCode()` + `userService.UpdateUser()`

#### 2.3.4. Редактирование email (клик по email)

**Запрос к БД:**
```sql
UPDATE users
SET email = $1
WHERE id = $2
```

**Сервис:** `userService.UpdateUser()`

#### 2.3.5. Редактирование телефона (клик по телефону)

**Запрос к БД:**
```sql
UPDATE users
SET phone_number = $1
WHERE id = $2
```

**Сервис:** `userService.UpdateUser()`

#### 2.3.6. Изменение роли (клик по роли)

**Запрос к БД:**
```sql
UPDATE users
SET role = $1
WHERE id = $2
```

**Сервис:** `userService.UpdateUser()`

#### 2.3.7. Изменение пароля (клик по хэшу пароля)

**Запрос к БД:**
```sql
UPDATE users
SET password_hash = $1
WHERE id = $2
```

**Сервис:** `userService.UpdateUser()`

### 2.4. Импорт пользователей из JSON

**Действие:** Нажатие "+" → "Импорт данных пользователей"

**Запрос к БД:** (для каждого пользователя в JSON)
```sql
INSERT INTO users (
    username,
    password_hash,
    email,
    phone_number,
    role,
    group_id
) VALUES ($1, $2, $3, $4, $5, $6)
```

**Сервис:** `userService.ParseUsersFromJSON()`

**Формат JSON:**
```json
[
  {
    "username": "Иванов Иван Иванович",
    "password": "password12345",
    "email": "ivanov@example.com",
    "phone_number": "89991234567",
    "role": "student"
  }
]
```

---

## 3. Управление группами

### 3.1. Просмотр списка групп

**Функция:** `ShowAdminGroupsWindow()`
**Файл:** [app/admin_main_window.go:425](app/admin_main_window.go#L425)

**Запрос к БД:**
```sql
SELECT * FROM student_groups
```

**Сервис:** `groupsService.GetAllGroups()`

### 3.2. Создание группы

**Действие:** Нажатие кнопки "+"

**Запрос к БД:**
```sql
INSERT INTO student_groups (code)
VALUES ($1)
```

**Сервис:** `groupsService.SaveGroup()`

**Валидация:**
- **Код группы:** `^\d{1,5}$` (от 1 до 5 цифр)

### 3.3. Просмотр группы

**Функция:** `ShowAdminGroupWindow()`
**Файл:** [app/admin_main_window.go:225](app/admin_main_window.go#L225)

**Действие:** Клик по кнопке с названием группы

**Запросы к БД:**
```sql
-- Получение студентов группы
SELECT
    u.id,
    u.username,
    u.email,
    u.phone_number,
    u.group_id
FROM users u
LEFT JOIN student_groups g ON u.group_id = g.id
WHERE g.code = $1 AND u.role = 'student'
```

**Сервис:** `userService.GetStudentsByGroup()`

### 3.4. Редактирование кода группы

**Действие:** Кнопка "Изменить код группы"

**Запрос к БД:**
```sql
UPDATE student_groups
SET code = $1
WHERE id = $2
```

**Сервис:** `groupsService.Update()`

### 3.5. Добавление студента в группу

**Действие:** Кнопка "+" в окне группы

**Запросы к БД:**
```sql
-- Получение студентов без группы
SELECT * FROM users
WHERE role = 'student' AND group_id IS NULL;

-- Обновление пользователя
UPDATE users
SET group_id = $1
WHERE id = $2
```

**Сервис:** `userService.GetStudentsWithoutGroup()` + `userService.UpdateUser()`

### 3.6. Удаление студента из группы

**Действие:** Клик по студенту → кнопка "Удалить пользователя из группы"

**Запрос к БД:**
```sql
UPDATE users
SET group_id = NULL
WHERE id = $1
```

**Сервис:** `userService.UpdateUser()`

### 3.7. Удаление группы

**Действие:** Кнопка "✖️" рядом с группой

**Запрос к БД:**
```sql
DELETE FROM student_groups
WHERE id = $1
```

**Сервис:** `groupsService.Delete()`

### 3.8. Импорт групп из JSON

**Действие:** Главное меню → "Импорт данных" → "Импорт групп из JSON"

**Запрос к БД:** (для каждой группы)
```sql
INSERT INTO student_groups (code)
VALUES ($1)
```

**Сервис:** `groupsService.ParseGroupsFromJSON()`

**Формат JSON:**
```json
[
  {"code": "101"},
  {"code": "202"}
]
```

---

## 4. Управление дисциплинами

### 4.1. Просмотр списка предметов

**Функция:** `ShowSubjectsWindow()`
**Файл:** [app/admin_main_window.go:660](app/admin_main_window.go#L660)

**Запрос к БД:**
```sql
SELECT * FROM subjects
```

**Сервис:** `subjectService.GetAllSubjects()`

### 4.2. Создание предмета

**Действие:** Кнопка "+"

**Запрос к БД:**
```sql
INSERT INTO subjects (name, code)
VALUES ($1, $2)
```

**Сервис:** `subjectService.SaveSubject()`

### 4.3. Просмотр предмета

**Функция:** `ShowSubjectWindow()`
**Файл:** [app/admin_main_window.go:518](app/admin_main_window.go#L518)

**Действие:** Клик по названию предмета

**Запросы к БД:**
```sql
-- Получение преподавателей предмета
SELECT
    u.id,
    u.username,
    u.email
FROM teacher_subjects ts
JOIN users u ON ts.teacher_id = u.id
WHERE ts.subject_id = $1
```

**Сервис:** `subjectService.GetTeachersBySubjectID()`

### 4.4. Редактирование предмета

**Действие:** Кнопка "Изменить предмет"

**Запрос к БД:**
```sql
UPDATE subjects
SET name = $1, code = $2
WHERE id = $3
```

**Сервис:** `subjectService.UpdateSubject()`

### 4.5. Добавление преподавателя к предмету

**Действие:** Кнопка "+" в окне предмета

**Запросы к БД:**
```sql
-- Получение всех преподавателей
SELECT * FROM users WHERE role = 'teacher';

-- Добавление связи
INSERT INTO teacher_subjects (subject_id, teacher_id)
VALUES ($1, $2)
```

**Сервис:** `userService.GetAllTeachers()` + `subjectService.AddTeacherToSubject()`

### 4.6. Удаление преподавателя от предмета

**Действие:** Кнопка "✖️" рядом с преподавателем

**Запрос к БД:**
```sql
DELETE FROM teacher_subjects
WHERE teacher_id = $1 AND subject_id = $2
```

**Сервис:** `subjectService.RemoveTeacherFromSubject()`

### 4.7. Удаление предмета

**Действие:** Кнопка "✖️" рядом с предметом

**Запрос к БД:**
```sql
DELETE FROM subjects
WHERE id = $1
```

**Сервис:** `subjectService.Delete()`

### 4.8. Импорт предметов из JSON

**Действие:** Главное меню → "Импорт данных" → "Импорт предметов из JSON"

**Запрос к БД:** (для каждого предмета)
```sql
INSERT INTO subjects (name, code)
VALUES ($1, $2)
```

**Сервис:** `subjectService.ParseSubjectsFromJSON()`

**Формат JSON:**
```json
[
  {"name": "Математика", "code": "MATH101"},
  {"name": "Физика", "code": "PHYS101"}
]
```

---

## 5. Управление расписанием

### 5.1. Выбор группы и фильтров

**Функция:** `ShowScheduleItemGroupsWindow()`
**Файл:** [app/admin_main_window.go:1421](app/admin_main_window.go#L1421)

**Фильтры:**
- **Группа** - выбор из списка групп
- **Неделя** - Нечётная/Чётная
- **Семестр** - Осенний/Весенний

**Запросы к БД:**
```sql
-- Получение всех групп
SELECT * FROM student_groups;

-- Получение элемента расписания
SELECT
    id, group_id, subject_id, teacher_id,
    room, day_of_week, start_time, end_time,
    week_type, semester
FROM schedule_items
WHERE group_id = $1
  AND week_type = $2
  AND semester = $3
  AND day_of_week = $4
  AND start_time = $5
```

**Сервис:** `groupsService.GetAllGroups()` + `scheduleItemService.GetScheduleItemByTimeGroupWeekSemestr()`

### 5.2. Просмотр расписания группы

**Отображение:** Таблица 9×7 (8 временных слотов + заголовок × 6 дней недели + время)

**Временные слоты:**
1. 8:00 - 9:30
2. 9:40 - 11:10
3. 11:20 - 12:50
4. 13:30 - 15:00
5. 15:10 - 16:40
6. 16:50 - 18:20
7. 18:25 - 19:55
8. 20:00 - 21:30

**Дни недели:**
- Понедельник (1)
- Вторник (2)
- Среда (3)
- Четверг (4)
- Пятница (5)
- Суббота (6)

### 5.3. Добавление занятия в расписание

**Функция:** `NewScheduleItemForm()`
**Файл:** [app/admin_main_window.go:2421](app/admin_main_window.go#L2421)

**Действие:** Клик по пустой ячейке в таблице

**Запросы к БД:**
```sql
-- Получение всех предметов
SELECT * FROM subjects;

-- Получение преподавателей предмета
SELECT u.* FROM teacher_subjects ts
JOIN users u ON ts.teacher_id = u.id
WHERE ts.subject_id = (SELECT id FROM subjects WHERE name = $1);

-- Сохранение элемента расписания
INSERT INTO schedule_items (
    group_id, subject_id, teacher_id,
    room, day_of_week, start_time, end_time,
    week_type, semester
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
```

**Сервис:**
- `subjectService.GetAllSubjects()`
- `subjectService.GetTeachersBySubjectName()`
- `scheduleItemService.SaveScheduleItem()`

**Шаги:**
1. Выбор предмета из списка
2. Выбор преподавателя (только те, кто ведёт этот предмет)
3. Ввод аудитории
4. Автоматическое определение дня недели и времени из клика

### 5.4. Редактирование/Удаление занятия

**Функция:** `UpdateOrDeleteScheduleItemForm()`
**Файл:** [app/admin_main_window.go:2500](app/admin_main_window.go#L2500)

**Действие:** Клик по заполненной ячейке

#### 5.4.1. Редактирование

**Запросы к БД:**
```sql
-- Обновление элемента расписания
UPDATE schedule_items
SET room = $1,
    week_type = $2,
    semester = $3,
    day_of_week = $4,
    start_time = $5,
    end_time = $6,
    group_id = $7,
    subject_id = $8,
    teacher_id = $9
WHERE id = $10
```

**Сервис:** `scheduleItemService.UpdateScheduleItem()`

#### 5.4.2. Удаление

**Запрос к БД:**
```sql
DELETE FROM schedule_items
WHERE id = $1
```

**Сервис:** `scheduleItemService.DeleteScheduleItem()`

### 5.5. Импорт расписания из JSON

**Действие:** Главное меню → "Импорт данных" → "Импорт расписания из JSON"

**Запрос к БД:** (для каждого элемента)
```sql
INSERT INTO schedule_items (
    group_id, subject_id, teacher_id,
    room, day_of_week, start_time, end_time,
    week_type, semester
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
```

**Сервис:** `scheduleItemService.ParseScheduleItemsFromJSON()`

**Формат JSON:**
```json
[
  {
    "group_id": 1,
    "subject_id": 1,
    "teacher_id": 2,
    "room": "101",
    "day_of_week": 1,
    "start_time": "8:00",
    "end_time": "9:30",
    "week_type": "odd",
    "semester": "fall"
  }
]
```

---

## 6. Импорт данных

**Функция:** `ShowImportDataWindow()`
**Файл:** [app/admin_main_window.go:101](app/admin_main_window.go#L101)

### Доступные операции:
1. **Импорт групп из JSON**
2. **Импорт пользователей из JSON**
3. **Импорт предметов из JSON**
4. **Импорт расписания из JSON**

Все импорты используют стандартный диалог выбора файла и парсят JSON в соответствующие структуры.

---

## Таблицы БД

### Таблица 1: `users` (Пользователи)
```sql
CREATE TABLE users (
    id BIGINT PRIMARY KEY,
    username TEXT NOT NULL,
    group_id BIGINT REFERENCES student_groups(id),
    password_hash VARCHAR(256) NOT NULL,
    email TEXT UNIQUE NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('student', 'teacher', 'admin')),
    created_at TIMESTAMP DEFAULT NOW(),
    last_login TIMESTAMP NULL
)
```

### Таблица 2: `student_groups` (Группы)
```sql
CREATE TABLE student_groups (
    id BIGINT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE
)
```

### Таблица 3: `subjects` (Предметы)
```sql
CREATE TABLE subjects (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    code TEXT NOT NULL UNIQUE
)
```

### Таблица 4: `teacher_subjects` (Связь преподавателей и предметов)
```sql
CREATE TABLE teacher_subjects (
    teacher_id BIGINT REFERENCES users(id),
    subject_id BIGINT REFERENCES subjects(id),
    PRIMARY KEY (teacher_id, subject_id)
)
```

### Таблица 5: `schedule_items` (Элементы расписания)
```sql
CREATE TABLE schedule_items (
    id SERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES student_groups(id),
    subject_id BIGINT NOT NULL REFERENCES subjects(id),
    teacher_id BIGINT NOT NULL REFERENCES users(id),
    room TEXT NOT NULL,
    day_of_week INT NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL,
    week_type TEXT NOT NULL CHECK (week_type IN ('even', 'odd', 'both')),
    semester TEXT NOT NULL DEFAULT 'current'
)
```

---

## Валидация данных

### Регулярные выражения:
- **Email:** `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
- **Пароль:** `^.{12,}$` (минимум 12 символов)
- **ФИО:** `[а-яА-ЯЁё]+\s+[а-яА-ЯЁё]+\s+[а-яА-ЯЁё]+`
- **Телефон:** `^(?:\+7|8)?9(?:\d{9})$`
- **Код группы:** `^\d{1,5}$`

### Ограничения:
- **День недели:** 1-7 (Пн-Вс)
- **Роль:** student, teacher, admin
- **Тип недели:** even (чётная), odd (нечётная), both (обе)
- **Семестр:** fall (осенний), spring (весенний), current (текущий)

---

## Примечания

1. Все окна администратора имеют кнопку "←" для возврата в предыдущее окно
2. Опасные операции (удаление) требуют подтверждения через диалог
3. Кнопки для добавления помечены "+" и имеют высокую важность (зелёный цвет)
4. Кнопки для удаления помечены "✖️" и имеют высокую опасность (красный цвой)
5. Поиск и фильтрация работают в реальном времени при нажатии кнопки "🔍"
6. Сортировка таблиц осуществляется кликом по заголовку столбца
7. Импорт данных поддерживает только формат JSON
