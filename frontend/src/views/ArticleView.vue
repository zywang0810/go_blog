<template>
  <div>
    <h1>{{ article.title }}</h1>
    <p>创建时间: {{ article.created_at }}</p>
    <a :href="`#/user/${article.user?.id}`">
      <p>作者: {{ article.user?.username || 'Unknown' }}</p>
    </a>
    <img :src="article.image" alt="Article Cover" class="article-cover" v-if="article.image" width="200">
    <p>{{ article.content }}</p>
    <p>有{{ likes }}人喜欢这篇文章</p>
    
    <!-- 点赞功能 -->
    <button @click="likeAritcle(article.id)">点赞</button>
  </div>
  <CommentCreate v-if="article?.id" :articleID="article.id" />
  <CommentsList v-if="article?.id" :articleID="article.id" />

</template>


<script>

import CommentCreate from '@/components/CommentCreate.vue'
import CommentsList from '@/components/CommentsList.vue';

export default {
  name: 'ArticleView',
  components: {
    CommentCreate,
    CommentsList
  },
  data() {
    return {
      likes: 0,
      article: []
    };
  },
  mounted() {
    this.getArticle()
    this.getArticleLikes(this.$route.params.id)
  },
  methods: {
    getArticle() {
      //jwt认证
      const authToken = localStorage.getItem('auth_token');
      const headers = {
        'Content-Type': 'application/json'
      };
      if (authToken) {
        headers.Authorization = authToken;
      }

      fetch(`/api/article/detail/${this.$route.params.id}`, { headers })
        .then(response => response.json())
        .then(data => {
          console.log('Fetched article:', data);
          this.article = data;
        }).catch(error => {
          console.error('Error fetching article:', error);
        });
    },
    likeAritcle(id){
      //jwt认证
      const authToken = localStorage.getItem('auth_token');
      const headers = {
        'Content-Type': 'application/json'
      };
      if (authToken) {
        headers.Authorization = authToken;
      }
      fetch(`/api/article/like/`, {
        method: 'POST',
        headers: headers,
        body: JSON.stringify({ id })
      })
      .then(response => response.json())
      .then(data => {
        console.log('Liked article:', data);
        // Update the article's like count in the UI
        this.article.likes++;
      })
      .catch(error => {
        console.error('Error liking article:', error);
      });
    },
    getArticleLikes(id){
      //jwt认证
      const authToken = localStorage.getItem('auth_token');
      const headers = {
        'Content-Type': 'application/json'
      };
      if (authToken) {
        headers.Authorization = authToken;
      }

      fetch(`/api/article/likes/${id}`, { headers })
      .then(response => response.json())
      .then(data => {
        console.log('Article likes:', data);
        // Update the article's like count in the UI
        this.likes = data.likes;
      })
      .catch(error => {
        console.error('Error fetching article likes:', error);
      });
    }
  }
}
</script>