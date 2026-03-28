<template>
    <form id="commentForm" @submit.prevent="handleSubmit">
        <div>
            <label for="content">内容:</label>
            <textarea id="content" v-model="content" required></textarea>
        </div>
        <button type="submit">发布</button>
    </form>
</template> 

<script>
    export default {
        name: 'CommentCreate',
        props: {
            articleID: {
                type: [String, Number],
                default: ''
            }
        },
        data() {
            return {
                user_id: '',
                content: ''
            }
        },
        computed: {
            article_id() {
                return this.articleID;
            }
        },
        mounted() {
            const payload = this.getPayloadFromToken(localStorage.getItem('auth_token'));
            this.user_id = payload.user_id || '';
            
            console.log('Mounted CommentCreate, user_id:', this.user_id); // 输出获取到的用户ID
        },
        methods:{
            getPayloadFromToken(authToken) {
            if (!authToken) {
                return {};
            }
            try {
                // authToken 格式为 "Bearer <jwt>"，取空格后的 jwt 部分。
                const jwtToken = authToken.split(' ')[1] || authToken;
                const payloadPart = jwtToken.split('.')[1];
                if (!payloadPart) {
                    return {};
                }

                // JWT 使用 base64url 编码，这里先转回标准 base64 再解码 JSON。
                const normalized = payloadPart.replace(/-/g, '+').replace(/_/g, '/');
                const decoded = decodeURIComponent(escape(window.atob(normalized)));
                return JSON.parse(decoded);
            } catch (error) {
                console.error('Error parsing jwt payload:', error);
                return {};
               }
            },
            handleSubmit(event) {
                const content = document.getElementById('content').value;
                const user_id = this.user_id; // 从组件的data属性获取用户ID
                const article_id = this.article_id; // 直接读取父组件传入的响应式文章ID

                if (!article_id) {
                    alert('文章信息还没加载完成，请稍后再试');
                    return;
                }

                console.log('用户ID:', user_id);
                console.log('文章ID:', article_id);
                console.log('内容:', content);

                fetch('/api/comment/create', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ content, user_id, article_id })
                })
                .then(response => response.json())
                .then(data => {
                    if (data.success === "true") {
                        // 发布成功，刷新评论列表或跳转到主页
                       window.location.href = '/';
                    } else {
                        alert('发布失败，请重试');
                    }
                })
                .catch(error => {
                    console.error('发布错误:', error);
                    alert('发布失败，请重试');
                });
            }
        }
    }
</script>