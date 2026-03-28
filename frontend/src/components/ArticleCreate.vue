<template>
    <div class="home-page create-page">
        <HomeSidebar />
        <main class="home-content">
            <Header />

            <section class="create-shell">
                <div class="create-shell__heading">
                    <p class="create-shell__eyebrow">Publish</p>
                    <h2>发布一篇新文章</h2>
                </div>

                <form id="articleForm" class="create-form" @submit.prevent="handleSubmit">
                    <div class="create-form__grid">
                        <label class="create-field" for="title">
                            <span class="create-field__label">标题</span>
                            <input type="text" id="title" v-model="title" required placeholder="给文章起一个清晰的标题">
                        </label>

                        <label class="create-field" for="image">
                            <span class="create-field__label">图片 URL</span>
                            <input type="text" id="image" v-model="image" placeholder="可选，保留原字段">
                        </label>
                    </div>

                    <label class="create-field create-field--full" for="content">
                        <span class="create-field__label">内容</span>
                        <textarea id="content" v-model="content" required placeholder="输入正文内容"></textarea>
                    </label>

                    <div class="create-form__footer">
                        <p>发布后将按原有逻辑跳转，不调整后端接口与返回处理。</p>
                        <button type="submit" class="create-form__submit">发布文章</button>
                    </div>
                </form>
            </section>
        </main>
    </div>
</template>

<script>
import Header from '@/components/Header.vue';
import HomeSidebar from '@/components/HomeSidebar.vue';

export default {
    name: 'ArticleCreate',
    components: {
        Header,
        HomeSidebar
    },
    data() {
        return {
            user_id: '',
            title: '',
            image: '',
            content: ''
        };
    },
    mounted() {
        this.user_id = this.getUserIDFromToken();
        console.log('Mounted ArticleCreate, user_id:', this.user_id);
    },
    methods: {
        handleSubmit() {
            const title = this.title;
            const content = this.content;
            const user_id = this.user_id;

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
                    if (data.success === 'true') {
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
                const jwtToken = authToken.split(' ')[1] || authToken;
                const payloadPart = jwtToken.split('.')[1];
                if (!payloadPart) {
                    return '';
                }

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
};
</script>

<style scoped lang="scss">
@import '@/styles/views/home.scss';
@import '@/styles/create/article_create.scss';

</style>