<template>
    <div class="comments-list">
        <h2>评论列表</h2>
        <ul>
        <li v-for="comment in comments" :key="comment.id">
            <p><strong>{{ comment.author }}</strong>: {{ comment.content }}</p>
        </li>
        </ul>
    </div>

</template>


<script>
export default {
    name: 'CommentsList',
    data() {
        return {
            comments: []
        };
    },
    props: {
        articleID: {
            type: Number,
            required: true
        }
    },
    computed: {
        article_id() {
            return this.articleID;
        }
    },
    mounted() {
        this.fetchComments();
    },
    methods: {
        fetchComments() {
            //jwt认证
            const authToken = localStorage.getItem('auth_token');
            const headers = {
                'Content-Type': 'application/json'
            };
            if (authToken) {
                headers.Authorization = authToken;
            }

            fetch(`/api/comment/comments/?article_id=${this.article_id}`, { headers })
                .then(response => response.json())
                .then(data => {
                    console.log('Fetched comments:', data);
                    // 这里可以将获取到的评论数据存储在组件的data属性中，以便在模板中渲染
                    this.comments = data;
                }).catch(error => {
                    console.error('Error fetching comments:', error);
                });
        }
    }
}
</script>