import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { MasterclassRepository } from '../../domain/repositories/masterclass.repository';
import { Masterclass } from '../../domain/models/masterclass.model';

@Injectable({ providedIn: 'root' })
export class GetMasterclassesUseCase {
  private readonly masterclassRepo = inject(MasterclassRepository);

  execute(): Observable<Masterclass[]> {
    return this.masterclassRepo.getMasterclasses();
  }
}

@Injectable({ providedIn: 'root' })
export class GetMasterclassByIdUseCase {
  private readonly masterclassRepo = inject(MasterclassRepository);

  execute(id: string): Observable<Masterclass | null> {
    return this.masterclassRepo.getMasterclassById(id);
  }
}

@Injectable({ providedIn: 'root' })
export class EnrollMasterclassUseCase {
  private readonly masterclassRepo = inject(MasterclassRepository);

  execute(id: string): Observable<boolean> {
    return this.masterclassRepo.enroll(id);
  }
}
