<template>
  <div class="login">
    <h1>登录</h1>
    <form id ="loginForm">
      <div>
        <label for="username">用户名:</label>
        <input type="text" id="username" v-model="username" required>
      </div>
      <div>
        <label for="password">密码:</label>
        <input type="password" id="password" v-model="password" required>
      </div>
      <button type="submit">登录</button>
    </form>
    <p>还没有账号？ <a href="#/register">注册</a></p>
  </div>
</template>

<script>
export default {
  name: 'LoginView',
  mounted() {
    const loginForm = document.getElementById('loginForm');
    loginForm.addEventListener('submit', this.handleLogin);
  },
  methods: {
    handleLogin(event) {
      event.preventDefault();
      const username = document.getElementById('username').value;
      const password = document.getElementById('password').value;
      console.log('用户名:', username);
      console.log('密码:', password);

      fetch('/api/user/login', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({ username, password })
      }).then(response => response.json())
        .then(data => {
          if (data.success === "true") {
            // 登录成功后把 JWT 存入 localStorage，后续请求通过 Authorization 头携带。
            if (data.token) {
              localStorage.setItem('auth_token', data.token);
            }
            // 跳转到主页
            window.location.href = '/';
          } else {
            alert('登录失败，请检查用户名和密码');
          }
        })
        .catch(error => {
          console.error('登录错误:', error);
          alert('登录失败，请检查用户名和密码');
        });
    }
  }
}
</script>
