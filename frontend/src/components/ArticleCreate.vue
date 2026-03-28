<template>
    <form id="articleForm">
        <div>
            <label for="title">标题:</label>
            <input type="text" id="title" v-model="title" required>
        </div>
        <div>
            <label for="image">图片URL:</label>
            <input type="text" id="image" v-model="image">
        </div>
        <div>
            <label for="content">内容:</label>
            <textarea id="content" v-model="content" required></textarea>
        </div>
        <button type="submit">发布</button>
    </form>

</template>

<script>

    export default {
        name: 'ArticleCreate',
        data() {
            return {
                user_id: ''
            }
        },
        mounted() {
            const articleForm = document.getElementById('articleForm');
            this.user_id = this.getUserIDFromToken(); // 从 JWT 获取用户ID并存储在组件的data属性中
            console.log('Mounted ArticleCreate, user_id:', this.user_id); // 输出获取到的用户ID
            articleForm.addEventListener('submit', this.handleSubmit);
        },
        methods:{
            handleSubmit(event) {
                event.preventDefault();
                const title = document.getElementById('title').value;
                const content = document.getElementById('content').value;
                const user_id = this.user_id; // 从组件的data属性获取用户ID
                console.log('用户ID:', user_id);
                console.log('标题:', title);
                console.log('内容:', content);

                fetch('/api/article/create', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ title, content, user_id })
                })
                .then(response => response.json())
                .then(data => {
                    if (data.success === "true") {
                        // 跳转到主页
                       window.location.href = '/';
                    } else {
                        alert('发布失败，请重试');
                    }
                })
                .catch(error => {
                    console.error('发布错误:', error);
                    alert('发布失败，请重试');
                });
            },
            getUserIDFromToken() {
                const authToken = localStorage.getItem('auth_token');
                if (!authToken) {
                    return '';
                }
                try {
                    // authToken 格式为 "Bearer <jwt>"，取空格后的 jwt 部分。
                    const jwtToken = authToken.split(' ')[1] || authToken;
                    const payloadPart = jwtToken.split('.')[1];
                    if (!payloadPart) {
                        return '';
                    }

                    // JWT 的 payload 是 base64url JSON，解码后读取 user_id。
                    const normalized = payloadPart.replace(/-/g, '+').replace(/_/g, '/');
                    const decoded = decodeURIComponent(escape(window.atob(normalized)));
                    const payload = JSON.parse(decoded);
                    return payload.user_id || '';
                } catch (error) {
                    console.error('Error parsing jwt payload:', error);
                    return '';
                }
            }
        }
    }
</script>