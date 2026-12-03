export interface MasterclassLesson {
  id: string;
  title: string;
  duration: string;
  videoUrl?: string;
  description?: string;
  completed?: boolean;
}

export interface MasterclassModule {
  id: string;
  title: string;
  lessons: MasterclassLesson[];
}

export interface Masterclass {
  id: string;
  title: string;
  subtitle: string;
  instructorName: string;
  instructorTitle: string;
  instructorAvatar: string;
  instructorBio?: string;
  price: number;
  originalPrice?: number;
  rating: number;
  enrolledCount: number;
  durationTotal: string;
  level: 'Beginner' | 'Intermediate' | 'Advanced' | 'All Levels';
  thumbnailUrl: string;
  badge?: string;
  description: string;
  whatYouWillLearn: string[];
  modules: MasterclassModule[];
  enrolled?: boolean;
}
