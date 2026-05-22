# Активы
<img width="788" height="328" alt="image" src="https://github.com/user-attachments/assets/868e5ec8-4a10-4519-a89c-8b15cd893734" />


# ЦПБ
### Цели безопасности
1.	Только аутентичные заказы от клиентов принимаются в обработку и распределяются между дронами.
2.	Только авторизованные эксплуатанты получают задания от агрегатора.
### Предположения безопасности
1.	Аутентичные сервисы, с которыми интегрируется агрегатор, благонадежны и безопасны.
2.	Сервисы агрегатора развернуты в доверенной среде, где гипервизор и ОС не скомпрометированы. (в рамках учебного проекта)

# Архитектура политики
## Диаграмма архитектуры политики

<img width="1237" height="659" alt="Снимок экрана 2026-05-23 013201" src="https://github.com/user-attachments/assets/586a91e9-c3a9-45c1-a59f-ec42ebd6c9d6" />



## Моделирование позитивных и негативных сценариев

<img width="1162" height="780" alt="image" src="https://github.com/user-attachments/assets/775f273f-f767-461d-a495-45db91119e6a" />
<img width="1009" height="748" alt="image" src="https://github.com/user-attachments/assets/ef9972bf-b6c4-43b4-8feb-31fc8b297e34" />
<img width="926" height="516" alt="image" src="https://github.com/user-attachments/assets/78d84679-7385-4692-a847-56ed22b39b07" />


# Шаблоны СКИБ
- Монитор безопасности ```src/security_monitor_component```
- Gateway ```src/gateway```
