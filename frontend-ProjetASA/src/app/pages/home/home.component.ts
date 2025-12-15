import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router } from '@angular/router';
import { NavSidebarComponent } from '../../shared/nav-sidebar/nav-sidebar.component';
import { PostService, Post } from '../../services/posts.service';
import { AuthService } from '../../services/auth.service';
import { finalize } from 'rxjs';

@Component({
  selector: 'app-home',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule, NavSidebarComponent],
  templateUrl: './home.component.html',
  styleUrls: ['./home.component.css']
})
export class HomeComponent implements OnInit {

  posts: Post[] = [];
  newPostContent: string = '';
  editingPostId: number | null = null;
  editContent: string = '';
  loading = false;
  search: string = '';

  constructor(private router: Router, private postService: PostService, public auth: AuthService) {}

  ngOnInit(): void {
    this.loadPosts();
  }

  logout() {
    this.auth.logout();
  }

  loadPosts() {
    this.loading = true;
    const u = this.auth.getCurrentUser();
    const userId = u ? u.id : undefined;
    this.postService.getPosts(userId)
      .pipe(finalize(() => this.loading = false))
      .subscribe(posts => {
        this.posts = posts;
      }, err => console.error(err));
  }

  addPost() {
    if (this.newPostContent.trim() === '') return;

    const current = this.auth.getCurrentUser();
    const newPost: Post = {
      author: current ? current.username : 'Invité',
      content: this.newPostContent
    };

    this.postService.addPost(newPost).subscribe(post => {
      this.posts.unshift(post); // ajoute en haut du fil
      this.newPostContent = '';
    }, err => console.error(err));
  }

  startEditing(post: Post) {
    this.editingPostId = post.id!;
    this.editContent = post.content;
  }

  saveEdit(post: Post) {
    if (this.editContent.trim() === '') return;

    const updated: Post = { ...post, content: this.editContent };

    if (!updated.id) {
      // fallback to local update
      post.content = this.editContent;
      this.editingPostId = null;
      return;
    }

    this.postService.updatePost(updated).subscribe(result => {
      // replace post in list
      const idx = this.posts.findIndex(p => p.id === result.id);
      if (idx !== -1) this.posts[idx] = result;
      this.editingPostId = null;
    }, err => {
      console.error('Erreur update post', err);
      // keep edit mode so user can retry
    });
  }

  cancelEdit() {
    this.editingPostId = null;
  }

  deletePost(post: Post) {
    if (!post.id) return;

    this.postService.deletePost(post.id).subscribe(() => {
      this.posts = this.posts.filter(p => p.id !== post.id);
    });
  }

  filteredPosts(): Post[] {
    const term = (this.search || '').trim().toLowerCase();
    if (!term) return this.posts;
    return this.posts.filter(p =>
      (p.author || '').toLowerCase().includes(term) ||
      (p.content || '').toLowerCase().includes(term)
    );
  }

  viewAuthor(username: string) {
    // Navigate to profile route with username param
    this.router.navigate(['/profil'], { queryParams: { user: username } });
  }
}
