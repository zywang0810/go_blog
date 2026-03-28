<template>
    <div>
        <h1>欢迎加入我们的博客</h1>
        <form id="registerForm">
        <div>
            <label for="username">用户名:</label>
            <input type="text" id="username" name="username" required>
        </div>
        <div>
            <label for="password">密码:</label>
            <input type="password" id="password" name="password" required>
        </div>
        <div>
            <label for="confirmPassword">确认密码:</label>
            <input type="password" id="confirmPassword" name="confirmPassword" required>
        </div>
        <button type="submit">注册</button>
        </form>
    </div>
</template>

<script>
    export default{
        name: 'RegisterView',
        mounted() {
            const registerForm = document.getElementById('registerForm');
            registerForm.addEventListener('submit', this.handleRegister);
        },
        methods: {
            handleRegister(event) {
                event.preventDefault();
                const username = document.getElementById('username').value;
                const password = document.getElementById('password').value;
                const confirmPassword = document.getElementById('confirmPassword').value;

                if (password !== confirmPassword) {
                    alert('两次输入的密码不一致，请重新输入');
                    return;
                }

                fetch('/api/user/register', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ username, password })
                }).then(response => response.json())
                  .then(data => {
                      if (data.success === "true") {
                          // 注册成功，跳转到登录页
                          window.location.href = '#/login';
                      } else {
                          alert('注册失败，请重试');
                      }
                  })
                  .catch(error => {
                      console.error('注册错误:', error);
                      alert('注册失败，请重试');
                  });
            }
        }
    }
</script>